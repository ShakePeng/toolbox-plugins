package main

import (
	"github.com/ShakePeng/toolbox/sdk"
	"log"
	"os"
	"strings"

	"github.com/egoist/mygo"
)

const deepSeekChatURL = "https://chat.deepseek.com/"

func main() {
	name := "Toolbox AI Chat"
	if os.Getenv("TOOLBOX_PLUGIN_MODE") == "dev" {
		name += " Dev"
	}
	mygo.App.SetName(name)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.WhenReady(func() {
		var w *mygo.Window
		go func() {
			err := sdk.Serve(os.Stdin, os.Stdout, func(c sdk.Command) (r sdk.Reply) {
				mygo.RunOnMain(func() {
					defer c.Recover(&r)
					if c.Action == "quickAction" {
						c.Action = "open"
					}
					switch c.Action {
					case "open":
						c.Logger().Info("打开 AI 对话窗口", "coldStart", w == nil)
						if w == nil {
							w = newChatWindow()
						}
						if w.IsMinimized() {
							w.Restore()
						}
						w.Show()
						w.Focus()
					case "theme", "status":
					default:
						r.Error = "未知命令"
					}
					if w != nil {
						r.Focused = w.IsFocused()
					}
				})
				return
			})
			if err != nil {
				log.Printf("AI 快问：%v", err)
			}
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func newChatWindow() *mygo.Window {
	w := mygo.NewWindow(mygo.WindowOptions{
		Title: "AI 快问", URL: deepSeekChatURL, Width: 1180, Height: 800, MinWidth: 480, MinHeight: 360, StateKey: "ai-chat-web",
		Page: mygo.PageOptions{Untrusted: true, SwipeNavigation: true},
	})

	// 不可信页面默认禁止跨源跳转，DeepSeek 的登录和本站跳转需要放行 http(s)。
	w.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
		if !strings.HasPrefix(e.URL, "https://") && !strings.HasPrefix(e.URL, "http://") {
			e.PreventDefault()
		}
	})
	return w
}
