package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ShakePeng/toolbox/sdk"
	"github.com/egoist/mygo"
)

//go:embed diffui/web
var diffFrontend embed.FS

type DiffWindow struct{}

func (*DiffWindow) Pin(ctx context.Context, pinned bool) {
	mygo.CallerWindow(ctx).SetAlwaysOnTop(pinned)
}

// 格式化时保留数字字面量，避免长订单号经 JavaScript 浮点数转换后丢失差异。
func (*DiffWindow) FormatJSON(text string, sortKeys bool) (string, error) {
	var out bytes.Buffer
	if !sortKeys {
		if err := json.Indent(&out, []byte(strings.TrimSpace(text)), "", "  "); err != nil {
			return "", err
		}
		return out.String(), nil
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return "", err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return "", fmt.Errorf("JSON 包含多余内容")
	}
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	return strings.TrimSuffix(out.String(), "\n"), nil
}

type diffFile struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

var diffFiles = mygo.NewEvent[[]diffFile]("diff-files")
var diffTheme = mygo.NewEvent[bool]("diff-light")
var diffError = mygo.NewEvent[string]("diff-error")

// 只接受系统文件管理器选中的路径，不向页面暴露按任意路径读文件的接口。
func readDiffFile(path string) (diffFile, error) {
	name := filepath.Base(path)
	info, err := os.Stat(path)
	if err != nil {
		return diffFile{}, err
	}
	if !info.Mode().IsRegular() {
		return diffFile{}, fmt.Errorf("%s 不是普通文件", name)
	}
	f, err := os.Open(path)
	if err != nil {
		return diffFile{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, (5<<20)+1))
	if err != nil {
		return diffFile{}, err
	}
	if len(data) > 5<<20 {
		return diffFile{}, fmt.Errorf("%s 超过 5 MB", name)
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return diffFile{}, fmt.Errorf("%s 不是 UTF-8 文本", name)
	}
	return diffFile{name, string(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))}, nil
}

func main() {
	name := "Toolbox File Diff"
	if os.Getenv("TOOLBOX_PLUGIN_MODE") == "dev" {
		name += " Dev"
	}
	mygo.App.SetName(name)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.SetFrontend(diffFrontend)
	mygo.Bind(&DiffWindow{})
	mygo.App.WhenReady(func() {
		var w *mygo.Window
		var light bool
		ready := make(chan struct{})
		go func() {
			err := sdk.Serve(os.Stdin, os.Stdout, func(c sdk.Command) (r sdk.Reply) {
				mygo.RunOnMain(func() {
					defer c.Recover(&r)
					if c.Action == "quickAction" {
						c.Action = "open"
					}
					switch c.Action {
					case "open":
						light = c.Light
						if w == nil {
							w = mygo.NewWindow(mygo.WindowOptions{
								Title: "文件对比", URL: fmt.Sprintf("/diffui/web/?light=%t", light),
								Width: 1160, Height: 780, MinWidth: 780, MinHeight: 480, StateKey: "file-diff",
							})
							w.Page().OnDidFinishLoad(func() {
								select {
								case <-ready:
								default:
									close(ready)
								}
							})
						}
						if w.IsMinimized() {
							w.Restore()
						}
						w.Show()
						w.Focus()
					case "theme":
						light = c.Light
					case "status":
					default:
						r.Error = "未知命令"
						return
					}
					if w == nil {
						r.Error = "窗口未打开"
						return
					}
					r.Light, r.Focused = light, w.IsFocused()
				})
				if r.Error != "" || c.Action == "status" {
					return
				}
				// 页面注册事件监听后再传入文件，避免首次冷启动时丢失选区。
				<-ready
				if err := diffTheme.Emit(w, r.Light); err != nil {
					r.Error = err.Error()
					return
				}
				if c.Action == "open" && len(c.Args) == 2 {
					start := time.Now()
					files := make([]diffFile, 2)
					for i, path := range c.Args {
						file, err := readDiffFile(path)
						if err != nil {
							c.Logger().Error("读取对比文件失败", "fileIndex", i, "durationMs", time.Since(start).Milliseconds())
							if sendErr := diffError.Emit(w, err.Error()); sendErr != nil {
								r.Error = sendErr.Error()
							}
							return
						}
						files[i] = file
					}
					c.Logger().Info("对比文件读取完成", "leftBytes", len(files[0].Text), "rightBytes", len(files[1].Text), "durationMs", time.Since(start).Milliseconds())
					if err := diffFiles.Emit(w, files); err != nil {
						r.Error = err.Error()
					}
				}
				return
			})
			if err != nil {
				log.Printf("文件对比：%v", err)
			}
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
