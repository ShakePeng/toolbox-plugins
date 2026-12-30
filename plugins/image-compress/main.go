package main

import (
	"encoding/json"
	"github.com/ShakePeng/toolbox/sdk"
	"github.com/egoist/mygo"
	"log"
	"os"
	"path/filepath"
)

type Settings struct {
	LightTheme    bool
	ImageCompress ImageCompressSettings
}
type app struct {
	settings   Settings
	quitting   bool
	compressor *imageCompressSession
	configPath string
}

func (a *app) persist() error {
	if a.configPath == "" {
		return nil
	}
	data, err := json.Marshal(a.settings.ImageCompress)
	if err == nil {
		err = os.WriteFile(a.configPath+".tmp", data, 0600)
	}
	if err == nil {
		err = os.Rename(a.configPath+".tmp", a.configPath)
	}
	if err != nil {
		log.Print(err)
	}
	return err
}
func (a *app) notify(s string) { log.Print(s) }
func (a *app) shutdown() {
	if a.compressor != nil {
		a.compressor.cancel()
	}
}
func (a *app) handle(c sdk.Command) (r sdk.Reply) {
	if c.Action == "open" {
		if a.compressor == nil {
			dir, err := mygo.App.Path(mygo.PathUserData)
			if err != nil {
				r.Error = err.Error()
				return
			}
			if err := os.MkdirAll(dir, 0700); err != nil {
				r.Error = err.Error()
				return
			}
			a.configPath = filepath.Join(dir, "compression.json")
			data, err := os.ReadFile(a.configPath)
			if os.IsNotExist(err) {
				data = c.Data
			} else if err != nil {
				r.Error = err.Error()
				return
			}
			a.settings.ImageCompress = defaultImageCompressSettings()
			if len(data) > 0 {
				if err = json.Unmarshal(data, &a.settings.ImageCompress); err != nil {
					r.Error = err.Error()
					return
				}
			}
			a.settings.ImageCompress.Enabled = true
		}
		a.showImageCompressor()
		a.compressor.traceID = c.TraceID
		c.Logger().Info("打开压缩窗口", "fileCount", len(c.Args))
		if len(c.Args) > 0 {
			a.compressor.addPaths(c.Args)
		}
	}
	if s := a.compressor; s != nil {
		if c.Action == "hide" {
			s.hide()
		}
		s.win.Invalidate()
		r.Visible = s.open
		// 关闭窗口只隐藏，尚未完成的写文件操作也要阻止升级和卸载。
		r.Busy = s.inflight > 0 || s.overwriting || s.zipping || s.quotaProbing
		for _, item := range s.items {
			if item.Saving {
				r.Busy = true
				break
			}
		}
		r.Focused = s.win.IsFocused()
	}
	return
}
func main() {
	name := "Toolbox Tiny"
	if os.Getenv("TOOLBOX_PLUGIN_MODE") == "dev" {
		name += " Dev"
	}
	mygo.App.SetName(name)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	a := &app{}
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.WhenReady(func() {
		go func() {
			err := sdk.Serve(os.Stdin, os.Stdout, func(c sdk.Command) (r sdk.Reply) {
				mygo.RunOnMain(func() {
					defer c.Recover(&r)
					if c.Action == "quickAction" {
						c.Action = "open"
					}
					if c.Action == "theme" || c.Action == "open" {
						a.settings.LightTheme = c.Light
					}
					r = a.handle(c)
					r.Light = c.Light
				})
				return
			})
			if err != nil {
				log.Print(err)
			}
			mygo.RunOnMain(func() { a.quitting = true; a.shutdown(); mygo.App.Quit() })
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
