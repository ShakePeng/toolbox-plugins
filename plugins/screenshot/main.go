package main

import (
	"github.com/ShakePeng/toolbox/sdk"
	"github.com/egoist/mygo"
	"log"
	"os"
)

type Settings struct{ LightTheme bool }
type app struct {
	settings Settings
	quitting bool
	capture  *captureSession
	pins     []*pinWindow
	notice   string
	traceID  string
}

func (a *app) toast(s string) { a.notice = s }
func (a *app) shutdown()      {}
func (a *app) handle(c sdk.Command) (r sdk.Reply) {
	if c.Action == "open" {
		a.notice = ""
		if a.capture == nil {
			a.traceID = c.TraceID
		}
		a.startCapture()
		if a.capture == nil {
			r.Error = a.notice
		}
	}
	r.Visible = a.capture != nil || len(a.pins) > 0
	return
}
func main() {
	name := "Toolbox Screenshot"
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
