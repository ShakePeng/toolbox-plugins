package main

import (
	"encoding/json"
	"github.com/ShakePeng/toolbox/sdk"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"log"
	"os"
	"path/filepath"
)

type app struct {
	settings struct {
		LightTheme  bool
		AISuppliers []AISupplier
	}
	configPath, toastMsg string
	win                  *mygo.Window
	aiDraft              *aiSupplierDraft
	aiTest               *supplierTest
	quitting             bool
	job                  *translationJob
}

func (a *app) load() error {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	a.configPath = filepath.Join(dir, "suppliers.json")
	b, err := os.ReadFile(a.configPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, &a.settings.AISuppliers)
}
func (a *app) persist(suppliers []AISupplier) error {
	b, err := json.Marshal(suppliers)
	if err != nil {
		return err
	}
	if err = os.WriteFile(a.configPath+".tmp", b, 0600); err != nil {
		return err
	}
	if err := os.Rename(a.configPath+".tmp", a.configPath); err != nil {
		return err
	}
	a.settings.AISuppliers = suppliers
	return nil
}
func (a *app) handle(c sdk.Command) (r sdk.Reply) {
	switch c.Action {
	case "open", "settings":
		if a.win == nil {
			a.win = mygo.NewWindow(mygo.WindowOptions{Title: "AI 供应商", Width: 760, Height: 660, MinWidth: 600, MinHeight: 480, Hidden: true, Content: ui.View(a.view)})
			a.win.OnClose(func(e *mygo.CloseEvent) {
				if !a.quitting {
					e.PreventDefault()
					a.closeAISupplier()
					a.win.Hide()
				}
			})
		}
		a.win.Show()
		a.win.Focus()
	case "theme":
		if a.win != nil {
			a.win.Invalidate()
		}
	case "suppliers":
		list := []supplierInfo{}
		for _, s := range a.settings.AISuppliers {
			if s.Enabled {
				list = append(list, supplierInfo{s.ID, s.Name, s.Models})
			}
		}
		r.Data, _ = json.Marshal(list)
	case "translate", "status":
		if len(c.Data) > 0 {
			a.translation(c, &r)
		}
	}
	if a.win != nil {
		r.Visible = a.win.IsVisible()
		r.Focused = a.win.IsFocused()
	}
	r.Busy = a.job != nil && !a.job.snapshot().Done || a.aiTest != nil && a.aiTest.result == "" || a.aiDraft != nil && a.aiDraft.Fetching
	return
}

type supplierInfo struct {
	ID, Name string
	Models   []string
}

func main() {
	name := "Toolbox AI Supplier"
	if os.Getenv("TOOLBOX_PLUGIN_MODE") == "dev" {
		name += " Dev"
	}
	mygo.App.SetName(name)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	a := &app{}
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.WhenReady(func() {
		go func() {
			if err := a.load(); err != nil {
				log.Print("加载供应商配置失败：", err)
				mygo.RunOnMain(mygo.App.Quit)
				return
			}
			err := sdk.Serve(os.Stdin, os.Stdout, func(c sdk.Command) (r sdk.Reply) {
				mygo.RunOnMain(func() {
					defer c.Recover(&r)
					if c.Action == "settings" || c.Action == "theme" || c.Action == "open" {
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
			mygo.RunOnMain(func() { a.quitting = true; mygo.App.Quit() })
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
