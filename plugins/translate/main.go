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
	settings          Settings
	quitting          bool
	providers         []Provider
	trans             *translationSession
	settingsRequested bool
}

func (a *app) resolvedProviders() []Provider { return a.providers }
func (a *app) openFeatureModal(string)       { a.settingsRequested = true }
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
	switch c.Action {
	case "open":
		if len(c.Args) < 3 {
			r.Error = "缺少翻译参数"
			return
		}
		var providers []Provider
		if err := json.Unmarshal(c.Data, &providers); err != nil {
			r.Error = err.Error()
			return
		}
		s.traceID = c.TraceID
		c.Logger().Info("翻译窗口请求", "providers", len(providers), "editing", c.Args[2] == "edit")
		a.providers = providers
		a.settings.TargetLang = c.Args[1]
		if c.Args[2] == "text" {
			s.translate(c.Args[0], resolveTargetLang(c.Args[1], c.Args[0]))
		} else {
			s.showNotice(c.Args[0], c.Args[2] == "edit")
		}
	case "status":
		s.receiveAI(c.Data)
	case "hide":
		s.hide()
	case "theme":
		s.refresh()
	}
	if s.ai != nil && (c.Action == "open" || c.Action == "status") {
		r.Data, _ = json.Marshal(s.ai)
		s.ai.Text = ""
	}
	r.Settings = a.settingsRequested
	a.settingsRequested = false
	if s.win != nil {
		r.Visible = s.win.IsVisible()
		r.Focused = s.win.IsFocused()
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
