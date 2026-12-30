package main

import (
	"github.com/egoist/mygo/ui"
	"time"
)

var icons = map[string]*ui.SVG{
	"alert":    ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3 2 20h20z"/><path d="M12 9v5M12 17h.01"/></svg>`)),
	"provider": ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 7.5h.01M7 16.5h.01"/></svg>`)),
	"check":    ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`)),
	"close":    ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18M6 6l12 12"/></svg>`)),
}

func icon(name string) *ui.SVG { return icons[name] }
func (a *app) view(c *ui.Context) {
	defer a.usePalette()()
	ui.Themed(c, a.windowTheme()).Fill().Children(func() {
		ui.Column(c).Fill().Background(colBg).Children(func() {
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Padding(24).Gap(20).Children(func() { a.aiSection(c) })
			})
			a.aiSupplierModal(c)
			if a.toastMsg != "" {
				ui.Text(c, a.toastMsg).Absolute().Bottom(16).LeftPercent(50).TranslatePercent(-50, 0).Padding(10, 14).Radius(12).Background(colBgSoft).TextColor(colText).IgnoreInput(true)
			}
		})
	})
}
func (a *app) toast(msg string) {
	a.toastMsg = msg
	if a.win == nil {
		return
	}
	time.AfterFunc(2600*time.Millisecond, func() {
		a.win.Update(func() {
			if a.toastMsg == msg {
				a.toastMsg = ""
			}
		})
	})
}

func (a *app) intro(c *ui.Context, eyebrow, title, desc string, right func()) {
	ui.Row(c).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(5).Children(func() {
			ui.Text(c, eyebrow).FontSize(11).Bold().TextColor(colTextMuted).LetterSpacing(1.4)
			ui.Text(c, title).FontSize(25).Bold().LetterSpacing(-0.8)
			ui.Text(c, desc).FontSize(13).TextColor(colTextSoft)
		})
		if right != nil {
			right()
		}
	})
}

func iconTile(c *ui.Context, name string, size, radius float32, bg, fg ui.Color) {
	ui.Row(c).Size(size, size).Center().Radius(radius).Background(bg).Children(func() {
		ui.Icon(c, icon(name)).FontSize(size * 0.46).TextColor(fg)
	})
}

func pill(c *ui.Context, text string, bg, fg ui.Color) {
	ui.Row(c).Padding(4, 8).Radius(999).Background(bg).Children(func() {
		ui.Text(c, text).FontSize(11).TextColor(fg)
	})
}

func primaryBtn(c *ui.Context, label string) ui.Element {
	return ui.Button(c, label).Background(colAccent).TextColor(colPrimaryTxt).Bold().MinHeight(38).Radius(10).Padding(0, 16)
}

type btnStyle int

const (
	btnConfirm btnStyle = iota
	btnDanger
)

// 在构建时取色，避免按钮预设一直保留启动时的主题。
func secondaryBtn(c *ui.Context, label string, style ...btnStyle) ui.Element {
	bg, fg := colBgSoft, colText
	if len(style) > 0 {
		switch style[0] {
		case btnConfirm:
			bg, fg = colAccent, colPrimaryTxt
		case btnDanger:
			bg, fg = colDanger, colPrimaryTxt
		}
	}
	return ui.Button(c, label).Background(bg).TextColor(fg).Border(1, colLine).MinHeight(38).Radius(10).Padding(0, 16)
}

func ghostBtn(c *ui.Context, label string) ui.Element {
	return ui.Button(c, label).Background(ui.Transparent).TextColor(colTextSoft).
		MinHeight(28).Radius(8).Padding(0, 8)
}

func settingsHeader(c *ui.Context, id, title, closeLabel string) bool {
	clicked := false
	ui.Row(c).AlignItems(ui.Center).Gap(10).Padding(0, 0, 14, 0).BorderColor(colLine).BorderWidth(0, 0, 1, 0).Children(func() {
		iconTile(c, id, 32, 9, colAccentSoft, colAccentStr)
		ui.Text(c, title).Grow(1).MinWidth(0).MaxLines(1).FontSize(19).Bold()
		b := ghostBtn(c, "").Label(closeLabel).Size(32, 32).Padding(0).Border(0, ui.Transparent).Center()
		b.Children(func() { ui.Icon(c, icon("close")).FontSize(16).TextColor(colTextSoft) })
		clicked = b.Clicked()
	})
	return clicked
}

func (a *app) modalField(c *ui.Context, label string, val *string, placeholder string) {
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).Width(112).FontSize(14)
		field := ui.TextInput(c.Key(label), val).Placeholder(placeholder).Label(label).Height(36).Grow(1).MinWidth(0)
		if label == "API Key" {
			field.Password()
		}
	})
}
