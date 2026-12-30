package searchkit

import (
	"fmt"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
	"time"
)

func (a *app) settings() {
	if a.win == nil {
		a.win = mygo.NewWindow(mygo.WindowOptions{Title: a.title + "设置", Width: 630, Height: 470, MinWidth: 480, MinHeight: 320, Hidden: true, Content: ui.View(a.view)})
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if !a.quit {
				e.PreventDefault()
				a.win.Hide()
			}
		})
	}
	if !a.win.IsVisible() {
		a.draft = config{slices.Clone(a.saved.Folders), slices.Clone(a.saved.Engines)}
		a.msg = ""
	}
	a.win.Show()
	a.win.Focus()
}
func (a *app) pick() {
	a.picking = true
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Directory: true, Multiple: true, Title: "选择项目所在的文件夹"})
		a.win.Update(func() {
			a.picking = false
			if err != nil {
				a.msg = err.Error()
				return
			}
			if len(paths) == 0 {
				return
			}
			defer a.changed()
			for _, p := range paths {
				if !slices.Contains(a.draft.Folders, p) {
					a.draft.Folders = append(a.draft.Folders, p)
				}
			}
		})
	}()
}

func (a *app) changed() {
	a.msg = ""
	if err := a.save(); err != nil {
		a.toast("保存失败：" + err.Error())
	}
}
func (a *app) toast(msg string) {
	a.msg = msg
	time.AfterFunc(2600*time.Millisecond, func() {
		a.win.Update(func() {
			if a.msg == msg {
				a.msg = ""
			}
		})
	})
}
func (a *app) view(c *ui.Context) {
	defer a.usePalette()()
	ui.Themed(c, a.windowTheme()).Fill().Children(func() {
		ui.Column(c).Fill().Background(colBg).Padding(20).Children(func() {
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Gap(12).Children(func() {
					if a.id == "web-search" {
						a.webSearchSettings(c)
					} else {
						a.projectFolderSection(c)
					}
				})
			})
			if a.msg != "" {
				ui.Text(c, a.msg).TextColor(colTextSoft).Background(colBgSoft).Padding(10).Radius(10)
			}
		})
	})
}
func (a *app) webSearchPresets() []engine {
	return []engine{{"百度", "bd", "https://www.baidu.com/s?wd=%s", "baidu"}, {"Google", "gg", "https://www.google.com/search?q=%s", "google"}, {"Bing", "bing", "https://www.bing.com/search?q=%s", "bing"}}
}
func (a *app) projectFolderSection(c *ui.Context) {
	ui.Row(c).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, "项目文件夹").FontSize(11).Bold().TextColor(colTextSoft)
			ui.Text(c, "只扫描每个文件夹的下一级目录，可添加多个。").
				FontSize(11).TextColor(colTextMuted)
		})
		if secondaryBtn(c, "添加文件夹", btnConfirm).Disabled(a.picking).Label(a.title + " 添加文件夹").Clicked() {
			a.pick()
		}
	})

	folders := a.draft.Folders
	if len(folders) == 0 {
		ui.Row(c).Padding(12).Radius(10).Background(ui.RGBA(255, 255, 255, 0.035)).
			Border(1, colLine).Children(func() {
			hint := "还没有项目文件夹。点击“添加文件夹”选择一个或多个目录。"
			if a.id == "fork" {
				hint = "还没有项目文件夹。点击“添加文件夹”选择存放 Git 仓库的目录。"
			}
			ui.Text(c, hint).FontSize(12).TextColor(colTextMuted)
		})
		return
	}
	ui.Column(c).Gap(6).Children(func() {
		for i, folder := range folders {
			i, folder := i, folder
			row := ui.Row(c.Key(a.id+"-folder-"+folder)).Gap(10).AlignItems(ui.Center).
				Padding(8, 0).BorderColor(colLine).BorderWidth(0, 0, 1, 0)
			row.Children(func() {
				ui.Icon(c, folderIcon).FontSize(15).TextColor(colTextSoft)
				ui.Text(c, folder).Grow(1).MinWidth(0).FontSize(12).
					TextColor(colTextSoft).MaxLines(1)
				if ghostBtn(c, "移除").Label("移除 " + folder).MinHeight(26).Clicked() {
					a.draft.Folders = slices.Delete(a.draft.Folders, i, i+1)
					a.changed()
				}
			})
		}
	})
}
func (a *app) webSearchSettings(c *ui.Context) {
	ui.Column(c).Gap(10).Children(func() {
		ui.Column(c).Gap(3).Children(func() {
			ui.Text(c, "搜索引擎").FontSize(11).Bold().TextColor(colTextSoft)
			ui.Text(c, "输入触发词 + 空格 + 关键词搜索网页；地址用 %s 表示关键词。").
				FontSize(11).TextColor(colTextMuted)
		})

		if len(a.draft.Engines) == 0 {
			ui.Row(c).Padding(12).Radius(10).Background(ui.RGBA(255, 255, 255, 0.035)).
				Border(1, colLine).Children(func() {
				ui.Text(c, "还没有添加搜索引擎，点击下方预设开始。").FontSize(12).TextColor(colTextMuted)
			})
		}
		for i := range a.draft.Engines {
			eng := &a.draft.Engines[i]
			ui.Column(c.Key("websearch-"+eng.ID)).Gap(8).Padding(8, 0, 14, 0).BorderColor(colLine).BorderWidth(0, 0, 1, 0).Children(func() {
				fieldLabel := func(text string) {
					ui.Text(c, text).FontSize(11).TextColor(colTextMuted).Width(52)
				}
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					fieldLabel("名称")
					if in := ui.TextInput(c.Key("websearch-name-"+eng.ID), &eng.Name).
						Placeholder("如 百度").Height(36).Grow(1); in.Changed() {
						a.changed()
					}
					if ghostBtn(c, "移除").Label("移除 " + webSearchName(*eng)).MinHeight(26).Clicked() {
						a.removeWebSearchEngine(eng.ID)
					}
				})
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					fieldLabel("触发词")
					if in := ui.TextInput(c.Key("websearch-command-"+eng.ID), &eng.Command).
						Placeholder("未设置").Height(36).Grow(1); in.Submitted() || in.FocusLeft() {
						// 触发词在浮窗里必须唯一，冲突时回退，避免永远匹配不到。
						if reason := a.webSearchCommandConflict(eng.ID, eng.Command); reason != "" {
							eng.Command = ""
							a.changed()
							a.toast(reason)
						} else {
							a.changed()
						}
					}
					if eng.Command != "" {
						if ghostBtn(c, "清除").Label("清除" + eng.Name + "触发词").Clicked() {
							eng.Command = ""
							a.changed()
						}
					} else {
						for _, preset := range a.webSearchPresets() {
							if preset.ID == eng.ID && ghostBtn(c, "恢复默认").Clicked() {
								if reason := a.webSearchCommandConflict(eng.ID, preset.Command); reason != "" {
									a.toast(reason)
								} else {
									eng.Command = preset.Command
									a.changed()
								}
							}
						}
					}
				})
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					fieldLabel("搜索地址")
					if in := ui.TextInput(c.Key("websearch-url-"+eng.ID), &eng.URL).
						Placeholder("https://www.baidu.com/s?wd=%s").
						Height(36).Grow(1); in.Changed() {
						a.changed()
					}
				})
				if strings.TrimSpace(eng.URL) != "" && !strings.Contains(eng.URL, "%s") {
					ui.Text(c, "搜索地址需要包含 %s 占位符").FontSize(11).TextColor(colDanger)
				}
			})
		}

		ui.Row(c).Gap(8).Children(func() {
			added := make(map[string]bool, len(a.draft.Engines))
			for _, eng := range a.draft.Engines {
				added[eng.ID] = true
			}
			for _, preset := range a.webSearchPresets() {
				if added[preset.ID] {
					continue
				}
				if secondaryBtn(c, "添加 "+preset.Name).Clicked() {
					a.addWebSearchPreset(preset.ID)
				}
			}
			if secondaryBtn(c, "自定义").Clicked() {
				a.addCustomWebSearch()
			}
		})
	})
}
func webSearchName(eng engine) string {
	if name := strings.TrimSpace(eng.Name); name != "" {
		return name
	}
	return strings.TrimSpace(eng.Command)
}
func (a *app) addWebSearchPreset(id string) {
	if a == nil {
		return
	}
	for _, eng := range a.draft.Engines {
		if eng.ID == id {
			a.toast("该搜索引擎已添加")
			return
		}
	}
	var preset engine
	for _, p := range a.webSearchPresets() {
		if p.ID == id {
			preset = p
			break
		}
	}
	if preset.ID == "" {
		return
	}
	if reason := a.webSearchCommandConflict(id, preset.Command); reason != "" {
		a.toast(reason)
		return
	}
	a.draft.Engines = append(a.draft.Engines, preset)
	a.changed()
}
func (a *app) addCustomWebSearch() {
	if a == nil {
		return
	}
	engine := engine{
		ID:   fmt.Sprintf("custom-%d", time.Now().UnixNano()),
		Name: "自定义",
	}
	a.draft.Engines = append(a.draft.Engines, engine)
	a.changed()
}
func (a *app) removeWebSearchEngine(id string) {
	if a == nil {
		return
	}
	engines := a.draft.Engines[:0]
	for _, eng := range a.draft.Engines {
		if eng.ID != id {
			engines = append(engines, eng)
		}
	}
	a.draft.Engines = engines
	a.changed()
}
func (a *app) webSearchCommandConflict(engineID, command string) string {
	command = strings.TrimSpace(command)
	if command == "" {
		return ""
	}
	for _, word := range a.reserved {
		if strings.EqualFold(word, command) {
			return "触发词已被其他功能占用"
		}
	}
	for _, eng := range a.draft.Engines {
		if eng.ID == engineID {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(eng.Command), command) {
			return "“" + command + "”已被其他搜索引擎占用"
		}
	}
	return ""
}
