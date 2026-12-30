package main

import (
	"encoding/json"
	"github.com/ShakePeng/toolbox/sdk"
	"github.com/egoist/mygo"
	"log"
	"os"
)

type Settings struct {
	LightTheme bool
	TargetLang string
}
type app struct {
	settings                   Settings
	quitting                   bool
	providers                  []Provider
	trans                      *translationSession
	configWindow               *mygo.Window
	configPath                 string
	draft                      *providerDraft
	request, langSel, toastMsg string
	test                       *pendingAI
}

func (a *app) resolvedProviders() []Provider { return a.providers }

func (a *app) shutdown() {
	if a.trans != nil {
		a.trans.hide()
	}
}
func (a *app) handle(c sdk.Command) (r sdk.Reply) {
	if a.trans == nil {
		a.trans = newTranslationSession(a)
	}
	s := a.trans
	if c.Action == "open" || c.Action == "settings" {
		if err := a.loadConfig(c); err != nil {
			r.Error = err.Error()
			return
		}
	}
	switch c.Action {
	case "settings":
		a.showSettings()
	case "open":
		if len(c.Args) < 3 {
			r.Error = "缺少翻译参数"
			return
		}
		s.traceID = c.TraceID
		if len(translationProviders(a.providers)) == 0 {
			a.showSettings()
		} else if c.Args[2] == "text" {
			s.translate(c.Args[0], resolveTargetLang(a.settings.TargetLang, c.Args[0]))
		} else {
			s.showNotice(c.Args[0], c.Args[2] == "edit")
		}
	case "status":
		if len(c.Data) > 0 {
			var msg struct {
				Suppliers                  []supplierInfo
				Message, Action, ID, Error string
				Done                       bool
			}
			if json.Unmarshal(c.Data, &msg) == nil {
				switch {
				case msg.ID == "":
					if d := a.draft; d != nil && d.Kind == "openai-compatible" {
						d.loading = false
						d.suppliers = msg.Suppliers
						d.loadErr = msg.Message
						d.action = msg.Action
						if msg.Message == "" {
							a.ensureDraftSupplier(d)
						}
					}
				case a.test != nil && msg.ID == a.test.ID:
					if msg.Done || msg.Error != "" {
						a.test = nil
						if msg.Error != "" {
							a.toast(msg.Error)
						} else {
							a.toast("AI 翻译：连接正常，翻译可用")
						}
					}
				default:
					s.receiveAI(c.Data)
				}
				if a.configWindow != nil {
					a.configWindow.Invalidate()
				}
			}
		}
	case "hide":
		s.hide()
	case "theme":
		s.refresh()
		if a.configWindow != nil {
			a.configWindow.Invalidate()
		}
	}
	if s.ai != nil && (c.Action == "open" || c.Action == "status") {
		r.Data, _ = json.Marshal(s.ai)
		s.ai.Text = ""
	}
	if a.test != nil && len(r.Data) == 0 {
		r.Data, _ = json.Marshal(a.test)
		a.test.Text = ""
	}
	if a.request != "" && len(r.Data) == 0 {
		r.Data, _ = json.Marshal(map[string]string{"ID": a.request})
		a.request = ""
	}
	r.Busy = a.test != nil
	if s.win != nil {
		r.Visible = s.win.IsVisible()
		r.Focused = s.win.IsFocused()
	}
	if a.configWindow != nil && a.configWindow.IsVisible() {
		r.Visible = true
		r.Focused = r.Focused || a.configWindow.IsFocused()
	}
	return
}
func main() {
	name := "Toolbox Translate"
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
			mygo.RunOnMain(func() { a.quitting = true; a.shutdown(); mygo.App.Quit() })
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
