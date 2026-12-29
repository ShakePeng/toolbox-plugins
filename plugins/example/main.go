package main

import (
	"log"
	"os"
	"strings"

	"github.com/ShakePeng/toolbox/sdk"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	name := "Toolbox Example"
	if os.Getenv("TOOLBOX_PLUGIN_MODE") == "dev" {
		name += " Dev"
	}
	mygo.App.SetName(name)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.WhenReady(func() {
		var light bool
		var message string
		w := mygo.NewWindow(mygo.WindowOptions{Title: "插件示例", Width: 420, Height: 200, Hidden: true, Content: ui.View(func(c *ui.Context) {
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
					defer c.Recover(&reply)
					switch c.Action {
					case "open":
						c.Logger().Info("打开示例窗口", "argCount", len(c.Args))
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
					reply.Light, reply.Focused, reply.Visible = light, w.IsFocused(), w.IsVisible()
				})
				return
			})
			if err != nil {
				log.Printf("示例插件：%v", err)
			}
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
