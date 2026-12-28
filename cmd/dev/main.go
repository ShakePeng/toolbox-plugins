// 从插件仓库根目录运行 go run ./cmd/dev example。
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"

	"strings"
	"time"

	"github.com/ShakePeng/toolbox/sdk"
	"github.com/fsnotify/fsnotify"
)

func main() {
	once := flag.Bool("install", false, "构建一次并保留本地插件")
	remove := flag.Bool("remove", false, "卸载本地插件")
	enable := flag.Bool("enable", false, "启用本地安装版")
	disable := flag.Bool("disable", false, "禁用本地安装版")
	flag.Parse()
	if flag.NArg() != 1 || flag.NFlag() > 1 {
		log.Fatal("用法：go run ./cmd/dev [-install|-remove|-enable|-disable] 插件ID")
	}
	id := flag.Arg(0)
	if !filepath.IsLocal(id) || filepath.Base(id) != id || id == "." {
		log.Fatal("无效插件 ID")
	}
	base, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	dir := filepath.Join(base, "Toolbox V3 Dev", "dev-plugins")
	marker := filepath.Join(dir, id+".disabled")
	if *enable || *disable {
		if err := setEnabled(dir, id, *enable); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *remove {
		if err := uninstall(filepath.Join(dir, id+".json"), ""); err != nil {
			log.Fatal(err)
		}
		if err := os.Remove(marker); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Fatal(err)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, dir, id, *once); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}

func setEnabled(dir, id string, enable bool) error {
	m, err := read(filepath.Join(dir, id+".json"))
	if err != nil {
		return err
	}
	if m.ID != id {
		return errors.New("插件 ID 不匹配")
	}
	marker := filepath.Join(dir, id+".disabled")
	if enable {
		err = os.Remove(marker)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	f, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return f.Close()
}

func run(ctx context.Context, dir, id string, once bool) error {
	path := filepath.Join(dir, id+".json")
	if !once {
		path = filepath.Join(dir, id+".dev.json")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	src := filepath.Join("plugins", id)
	// 专用工作区只包含当前插件和 SDK，不影响开发者的其他项目。
	work, err := os.MkdirTemp("", "toolbox-work-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	source, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	sdkDir, err := filepath.Abs("sdk")
	if err != nil {
		return err
	}
	config := fmt.Sprintf("go 1.27.3\nuse %q\nreplace github.com/ShakePeng/toolbox/sdk => %q\n", source, sdkDir)
	if err = os.WriteFile(filepath.Join(work, "go.work"), []byte(config), 0600); err != nil {
		return err
	}
	build := func() (string, error) { return install(ctx, src, path, filepath.Join(work, "go.work")) }
	if once {
		_, err := build()
		return err
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	for _, root := range []string{src, sdkDir} {
		if err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				return nil
			}
			if strings.HasPrefix(d.Name(), ".") || d.Name() == "build" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return w.Add(p)
		}); err != nil {
			return err
		}
	}
	var owned string
	defer func() {
		if owned != "" {
			if err := uninstall(path, owned); err != nil {
				log.Print(err)
			}
		}
	}()
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-w.Events:
			if !ok {
				return nil
			}
			if !event.Has(fsnotify.Chmod) {
				timer.Reset(250 * time.Millisecond)
			}
		case err := <-w.Errors:
			return err
		case <-timer.C:
			entry, err := build()
			if err != nil {
				log.Printf("构建失败，保留上次版本：%v", err)
				continue
			}
			owned = entry
		}
	}
}

func read(path string) (sdk.Manifest, error) {
	var m sdk.Manifest
	data, err := os.ReadFile(path)
	if err != nil {
		return m, err
	}
	if err = json.Unmarshal(data, &m); err != nil {
		return m, err
	}
	if err = m.Validate(); err != nil {
		return m, err
	}
	return m, nil
}

func install(ctx context.Context, src, path, work string) (string, error) {
	m, err := read(filepath.Join(src, "manifest.json"))
	if err != nil {
		return "", err
	}
	if filepath.Base(src) != m.ID {
		return "", errors.New("目录名和插件 ID 必须相同")
	}
	dir := filepath.Dir(path)
	m.Entry = fmt.Sprintf("%s-%d", m.ID, time.Now().UnixNano())
	if runtime.GOOS == "windows" {
		m.Entry += ".exe"
	}
	bin := filepath.Join(dir, m.Entry)
	if m.Type != "" {
		data, err := os.ReadFile(filepath.Join(src, "manifest.json"))
		if err != nil {
			return "", err
		}
		if err = os.WriteFile(bin, data, 0600); err != nil {
			return "", err
		}
	} else {
		args := []string{"build", "-buildvcs=false", "-o", bin}
		if runtime.GOOS == "windows" {
			args = append(args, "-ldflags=-H=windowsgui")
		}
		cmd := exec.CommandContext(ctx, "go", append(args, ".")...)
		cmd.Dir = src
		cmd.Env = append(os.Environ(), "GOWORK="+work)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return "", err
		}
	}
	// 先生成独立文件，成功后再原子切换清单。Windows 不能覆盖运行中的程序。
	data, err := json.Marshal(m)
	tmp := bin + ".tmp"
	if err == nil {
		err = os.WriteFile(tmp, data, 0600)
	}
	old, readErr := read(path)
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		log.Printf("读取上次构建：%v", readErr)
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
		os.Remove(bin)
		return "", err
	}
	if old.ID == m.ID {
		cleanup(path, old)
	}
	log.Printf("已注册 %s，在 Toolbox V3 Dev 启动器输入 %s", m.Name, m.Keyword)
	return m.Entry, nil
}

func uninstall(path, owned string) error {
	m, err := read(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if m.ID+".json" != filepath.Base(path) && m.ID+".dev.json" != filepath.Base(path) {
		return errors.New("插件清单 ID 不匹配")
	}
	if owned != "" && owned != m.Entry {
		return nil
	}
	if err = os.Remove(path); err != nil {
		return err
	}
	cleanup(path, m)
	return nil
}

func cleanup(path string, m sdk.Manifest) {
	if !m.ValidEntry() {
		return
	}
	bin := filepath.Join(filepath.Dir(path), m.Entry)
	var err error
	for attempt := 0; attempt < 12; attempt++ {
		err = os.Remove(bin)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return
		}
		if runtime.GOOS != "windows" {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if err != nil {
		log.Printf("清理旧构建：%v", err)
	}
}
