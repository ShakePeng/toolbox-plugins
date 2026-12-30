// toolbox-plugin 是插件开发工具：生成插件项目、构建并注册到宿主开发插件目录、监听改动热重载。
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"text/template"
	"time"

	"github.com/ShakePeng/toolbox/sdk"
	"github.com/fsnotify/fsnotify"
)

const usage = `用法：
  toolbox-plugin init [-name 名称] [目录]   生成插件项目骨架（默认当前目录，目录名作为插件 ID）
  toolbox-plugin run [目录]                构建并注册到宿主 dev-plugins，监听改动热重载
  toolbox-plugin install [目录]            构建一次并保留本地安装
  toolbox-plugin remove <插件 ID>          卸载本地插件
  toolbox-plugin enable <插件 ID>          启用本地安装版
  toolbox-plugin disable <插件 ID>         停用本地安装版

run 与 install 支持 -app 指定宿主应用（Toolbox 或 Toolbox V3 Dev），默认自动选择。
Toolbox 3.2 起请在「插件开发」中点击「添加项目」。除 init 外的管理命令仅适用于旧宿主。`

const (
	sdkModule   = "github.com/ShakePeng/toolbox/sdk"
	sdkVersion  = "v0.2.0"
	mygoVersion = "v0.8.3"
	goVersion   = "1.27.3"
	devHost     = "Toolbox V3 Dev"
	releaseHost = "Toolbox"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("toolbox-plugin: ")
	if len(os.Args) < 2 {
		log.Fatal(usage)
	}
	var err error
	if os.Args[1] != "init" {
		log.Print("本地目录命令仅兼容旧宿主。Toolbox 3.2 起请直接导入项目目录。")
	}
	switch os.Args[1] {
	case "init":
		err = runInit(os.Args[2:])
	case "run":
		err = runServe(false, os.Args[2:])
	case "install":
		err = runServe(true, os.Args[2:])
	case "remove":
		err = runRemove(os.Args[2:])
	case "enable":
		err = runEnabled(os.Args[2:], true)
	case "disable":
		err = runEnabled(os.Args[2:], false)
	case "help", "-h", "--help":
		fmt.Println(usage)
	default:
		err = fmt.Errorf("未知命令 %s\n%s", os.Args[1], usage)
	}
	if err != nil {
		log.Fatal(err)
	}
}

// hostDir 定位宿主的 dev-plugins 目录；未指定时优先使用已存在的开发版数据目录。
func hostDir(app string) (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	if app == "" {
		app = releaseHost
		if _, err := os.Stat(filepath.Join(base, devHost)); err == nil {
			app = devHost
		}
	}
	return filepath.Join(base, app, "dev-plugins"), nil
}

func hostLabel(dir string) string {
	app := filepath.Base(filepath.Dir(dir))
	if app == releaseHost {
		return releaseHost + "，需用 --dev 启动"
	}
	return app + "，开发版"
}

var mainTemplate = template.Must(template.New("main.go").Parse(`package main

import (
	"log"
	"os"
	"strings"

	"github.com/ShakePeng/toolbox/sdk"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	name := {{printf "%q" .AppName}}
	if os.Getenv("TOOLBOX_PLUGIN_MODE") == "dev" {
		name += " Dev"
	}
	mygo.App.SetName(name)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.WhenReady(func() {
		var light bool
		var message string
		w := mygo.NewWindow(mygo.WindowOptions{Title: {{printf "%q" .Name}}, Width: 420, Height: 200, Hidden: true, Content: ui.View(func(c *ui.Context) {
			theme := ui.DarkTheme()
			if light {
				theme = ui.LightTheme()
			}
			ui.Themed(c, theme).Fill().Children(func() {
				ui.Column(c).Fill().Center().Children(func() { ui.Text(c, message).FontSize(18).Bold() })
			})
		})})
		go func() {
			err := sdk.Serve(os.Stdin, os.Stdout, func(c sdk.Command) (reply sdk.Reply) {
				mygo.RunOnMain(func() {
					switch c.Action {
					case "open":
						message = strings.Join(c.Args, " ")
						light = c.Light
						if w.IsMinimized() {
							w.Restore()
						}
						w.Show()
						w.Focus()
					case "theme":
						light = c.Light
					case "status":
					default:
						reply.Error = "未知命令"
						return
					}
					if c.Action != "status" {
						w.Update(func() {})
					}
					reply.Light, reply.Focused = light, w.IsFocused()
				})
				return
			})
			if err != nil {
				log.Printf("%s：%v", name, err)
			}
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
`))

var modTemplate = template.Must(template.New("go.mod").Parse(`module {{.ID}}

go {{.GoVersion}}

tool github.com/egoist/mygo/cmd/mygo

require (
	{{.SDKModule}} {{.SDKVersion}}
	github.com/egoist/mygo {{.MyGoVersion}}
)
`))

type mygoConfig struct {
	Name       string `json:"name"`
	Identifier string `json:"identifier"`
	Version    string `json:"version"`
	Out        string `json:"out"`
}

func runInit(args []string) error {
	set := flag.NewFlagSet("init", flag.ContinueOnError)
	name := set.String("name", "", "插件显示名称，默认与插件 ID 相同")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() > 1 {
		return errors.New("用法：toolbox-plugin init [-name 名称] [目录]")
	}
	dir := "."
	if set.NArg() == 1 {
		dir = set.Arg(0)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	id := filepath.Base(abs)
	m := sdk.Manifest{ID: id, Name: id, Keyword: id, APIVersion: sdk.APIVersion}
	if *name != "" {
		m.Name = *name
	}
	if err := m.Validate(); err != nil {
		return fmt.Errorf("目录名 %q 不能作为插件 ID：%w", id, err)
	}
	if entries, err := os.ReadDir(abs); err == nil && len(entries) > 0 {
		return fmt.Errorf("目录 %s 不为空", abs)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(abs, 0755); err != nil {
		return err
	}
	manifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	config, err := json.MarshalIndent(mygoConfig{Name: "Toolbox " + m.Name, Identifier: "com.example.toolbox.plugin." + id, Version: "0.1.0", Out: "build"}, "", "  ")
	if err != nil {
		return err
	}
	var mod, source bytes.Buffer
	if err := modTemplate.Execute(&mod, struct{ ID, GoVersion, SDKModule, SDKVersion, MyGoVersion string }{id, goVersion, sdkModule, sdkVersion, mygoVersion}); err != nil {
		return err
	}
	if err := mainTemplate.Execute(&source, struct{ AppName, Name string }{"Toolbox " + m.Name, m.Name}); err != nil {
		return err
	}
	files := []struct {
		name    string
		content string
	}{
		{"manifest.json", string(manifest) + "\n"},
		{"mygo.json", string(config) + "\n"},
		{"CHANGELOG.md", "# 更新日志\n\n## [Unreleased]\n"},
		{"go.mod", mod.String()},
		{"main.go", source.String()},
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(abs, f.name), []byte(f.content), 0644); err != nil {
			return err
		}
	}
	log.Printf("已生成插件项目 %s（%s）", id, abs)
	fmt.Println("下一步：")
	fmt.Printf("  cd %s\n", abs)
	fmt.Println("  go mod tidy")
	fmt.Println("在 Toolbox 的「插件开发」中点击「添加项目」")
	return nil
}

// sourceDir 解析插件目录：目录参数、当前目录，或当前目录下的 plugins/<参数>。
func sourceDir(arg string) (string, error) {
	if arg == "" {
		arg = "."
	}
	for _, dir := range []string{arg, filepath.Join("plugins", arg)} {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return "", err
		}
		if info, err := os.Stat(filepath.Join(abs, "manifest.json")); err == nil && info.Mode().IsRegular() {
			return abs, nil
		}
	}
	return "", fmt.Errorf("%s 不是插件目录（缺少 manifest.json）", arg)
}

func readManifest(src string) (sdk.Manifest, error) {
	var m sdk.Manifest
	data, err := os.ReadFile(filepath.Join(src, "manifest.json"))
	if err != nil {
		return m, err
	}
	if err = json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("解析 manifest.json：%w", err)
	}
	if err = m.Validate(); err != nil {
		return m, err
	}
	return m, nil
}

// localSDK 优先使用同级宿主的 SDK，其次使用仓库副本，独立项目返回空串。
func localSDK(src string) string {
	dir := src
	for {
		sdkDir := filepath.Join(dir, "sdk")
		if data, err := os.ReadFile(filepath.Join(sdkDir, "go.mod")); err == nil && strings.Contains(string(data), "module "+sdkModule) {
			hostSDK := filepath.Join(dir, "..", "toolbox", "sdk")
			if data, err := os.ReadFile(filepath.Join(hostSDK, "go.mod")); err == nil && strings.Contains(string(data), "module "+sdkModule) {
				return hostSDK
			}
			return sdkDir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// workspace 为仓库内的插件创建临时 go.work 以使用本地 SDK，返回工作区路径与需要监听的目录。
func workspace(ctx context.Context, src string) (string, []string, error) {
	sdkDir := localSDK(src)
	if sdkDir == "" {
		return "", []string{src}, nil
	}
	dir, err := os.MkdirTemp("", "toolbox-plugin-")
	if err != nil {
		return "", nil, err
	}
	content := fmt.Sprintf("go %s\n\nuse (\n\t%q\n)\n\nreplace %s => %q\n", goVersion, src, sdkModule, sdkDir)
	path := filepath.Join(dir, "go.work")
	if err = os.WriteFile(path, []byte(content), 0600); err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	// 进程退出时清理临时工作区。
	context.AfterFunc(ctx, func() { os.RemoveAll(dir) })
	return path, []string{src, sdkDir}, nil
}

// build 构建插件并把描述文件写入宿主开发插件目录，返回入口绝对路径。
func build(ctx context.Context, src, path, work, label string) (string, error) {
	m, err := readManifest(src)
	if err != nil {
		return "", err
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	entry := fmt.Sprintf("%s-%d%s", m.ID, time.Now().UnixNano(), ext)
	bin := filepath.Join(filepath.Dir(path), entry)
	needsTidy := false
	if m.Type == "" {
		if _, err := os.Stat(filepath.Join(src, "go.sum")); errors.Is(err, os.ErrNotExist) && work == "" {
			needsTidy = true
		}
		if needsTidy {
			log.Printf("首次构建 %s，先执行 go mod tidy 下载依赖", m.ID)
			if err := goCommand(ctx, src, "", "mod", "tidy").Run(); err != nil {
				return "", fmt.Errorf("go mod tidy：%w", err)
			}
		}
		args := []string{"build", "-buildvcs=false", "-o", bin}
		if runtime.GOOS == "windows" {
			args = append(args, "-ldflags=-H=windowsgui")
		}
		args = append(args, ".")
		if err := goCommand(ctx, src, work, args...).Run(); err != nil {
			return "", fmt.Errorf("构建失败：%w", err)
		}
	} else {
		data, err := os.ReadFile(filepath.Join(src, "manifest.json"))
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(bin, data, 0600); err != nil {
			return "", err
		}
	}
	m.Entry = entry
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".dev-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}
	log.Printf("已注册 %s，在宿主启动器输入 %s（宿主：%s）", m.ID, m.Keyword, label)
	return bin, nil
}

// goCommand 启动 go 命令；work 非空时以临时 go.work 覆盖 GOWORK。
func goCommand(ctx context.Context, dir, work string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	if work != "" {
		cmd.Env = append(cmd.Env, "GOWORK="+work)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd
}

// watchDirs 监听目录及其子目录中的源码改动，返回 chan 供调用方防抖。
func watchDirs(ctx context.Context, roots []string) (*fsnotify.Watcher, <-chan struct{}, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, nil, err
	}
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				base := d.Name()
				if path != root && (strings.HasPrefix(base, ".") || base == "build" || base == "node_modules") {
					return filepath.SkipDir
				}
				return watcher.Add(path)
			}
			return nil
		})
		if err != nil {
			watcher.Close()
			return nil, nil, err
		}
	}
	changes := make(chan struct{}, 1)
	go func() {
		defer watcher.Close()
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-watcher.Events:
				if !ok {
					return
				}
				if e.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) != 0 {
					select {
					case changes <- struct{}{}:
					default:
					}
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Printf("监听失败：%v", err)
			}
		}
	}()
	return watcher, changes, nil
}

func uninstall(path, owned string) error {
	var m sdk.Manifest
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err == nil && json.Unmarshal(data, &m) == nil && m.ValidEntry() {
		bin := filepath.Join(filepath.Dir(path), m.Entry)
		if owned == "" || bin == owned {
			if err := os.Remove(bin); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// cleanup 删除该插件遗留的旧二进制，保留仍被描述文件引用的入口。
func cleanup(dir, id string) {
	entries, _ := os.ReadDir(dir)
	keep := map[string]bool{}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var m sdk.Manifest
		if data, err := os.ReadFile(filepath.Join(dir, e.Name())); err == nil && json.Unmarshal(data, &m) == nil {
			keep[m.Entry] = true
		}
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), id+"-") && !keep[e.Name()] {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

func setEnabled(dir, id string, enable bool) error {
	data, err := os.ReadFile(filepath.Join(dir, id+".json"))
	if err != nil {
		return fmt.Errorf("读取本地插件 %s：%w", id, err)
	}
	var m sdk.Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	if m.ID != id {
		return fmt.Errorf("描述文件里的插件 ID 是 %s", m.ID)
	}
	marker := filepath.Join(dir, id+".disabled")
	if enable {
		if err := os.Remove(marker); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		log.Printf("已启用 %s", id)
		return nil
	}
	if err := os.WriteFile(marker, nil, 0600); err != nil {
		return err
	}
	log.Printf("已停用 %s", id)
	return nil
}

func validID(id string) error {
	if !filepath.IsLocal(id) || filepath.Base(id) != id {
		return fmt.Errorf("插件 ID 无效：%s", id)
	}
	return nil
}

// runServe 处理 run（once=false，监听热重载）与 install（once=true）。
func runServe(once bool, args []string) error {
	cmdName := "run"
	if once {
		cmdName = "install"
	}
	set := flag.NewFlagSet(cmdName, flag.ContinueOnError)
	app := set.String("app", "", "宿主应用名：Toolbox 或 Toolbox V3 Dev，默认自动选择")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() > 1 {
		return fmt.Errorf("用法：toolbox-plugin %s [目录]", cmdName)
	}
	src, err := sourceDir(set.Arg(0))
	if err != nil {
		return err
	}
	dir, err := hostDir(*app)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	m, err := readManifest(src)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	work, roots, err := workspace(ctx, src)
	if err != nil {
		return err
	}
	label := hostLabel(dir)
	if once {
		path := filepath.Join(dir, m.ID+".json")
		if _, err := build(ctx, src, path, work, label); err != nil {
			return err
		}
		cleanup(dir, m.ID)
		if err := os.Remove(filepath.Join(dir, m.ID+".disabled")); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	path := filepath.Join(dir, m.ID+".dev.json")
	log.Printf("正在监听 %s（Ctrl+C 结束）", src)
	watcher, changes, err := watchDirs(ctx, roots)
	if err != nil {
		return err
	}
	defer watcher.Close()
	var owned string
	defer func() {
		if owned != "" {
			uninstall(path, owned)
			cleanup(dir, m.ID)
		}
	}()
	rebuild := func() {
		old := owned
		entry, err := build(ctx, src, path, work, label)
		if err != nil {
			log.Print(err)
			return
		}
		if old != "" && old != entry {
			os.Remove(old)
		}
		owned = entry
	}
	rebuild()
	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		<-timer.C
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-changes:
			timer.Reset(250 * time.Millisecond)
		case <-timer.C:
			rebuild()
		}
	}
}

func runRemove(args []string) error {
	set := flag.NewFlagSet("remove", flag.ContinueOnError)
	app := set.String("app", "", "宿主应用名：Toolbox 或 Toolbox V3 Dev，默认自动选择")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 1 {
		return errors.New("用法：toolbox-plugin remove <插件 ID>")
	}
	id := set.Arg(0)
	if err := validID(id); err != nil {
		return err
	}
	dir, err := hostDir(*app)
	if err != nil {
		return err
	}
	for _, name := range []string{id + ".json", id + ".dev.json"} {
		if err := uninstall(filepath.Join(dir, name), ""); err != nil {
			return err
		}
	}
	if err := os.Remove(filepath.Join(dir, id+".disabled")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	log.Printf("已卸载 %s", id)
	return nil
}

func runEnabled(args []string, enable bool) error {
	name := "enable"
	if !enable {
		name = "disable"
	}
	set := flag.NewFlagSet(name, flag.ContinueOnError)
	app := set.String("app", "", "宿主应用名：Toolbox 或 Toolbox V3 Dev，默认自动选择")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() != 1 {
		return fmt.Errorf("用法：toolbox-plugin %s <插件 ID>", name)
	}
	id := set.Arg(0)
	if err := validID(id); err != nil {
		return err
	}
	dir, err := hostDir(*app)
	if err != nil {
		return err
	}
	return setEnabled(dir, id, enable)
}
