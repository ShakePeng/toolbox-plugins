package searchkit

import "github.com/egoist/mygo/ui"

// 默认深色，浅色只在对应窗口的同步构建期间生效。
var (
	colBg         = ui.Hex("#1d2025")
	colBgElevated = ui.Hex("#171a1e")
	colBgSoft     = ui.Hex("#343a42")
	colBgHover    = ui.Hex("#3d454f")
	colLine       = ui.Hex("#363c44")
	colLineStrong = ui.Hex("#505a66")
	colText       = ui.Hex("#f4f7fa")
	colTextSoft   = ui.Hex("#cbd3de")
	colTextMuted  = ui.Hex("#a4b0bf")
	colAccent     = ui.Hex("#78baff")
	colAccentSoft = ui.Hex("#233c57")
	colAccentStr  = ui.Hex("#92caff")
	colDanger     = ui.Hex("#ff8989")
	colSuccess    = ui.Hex("#62dca2")
	colCard       = ui.Hex("#272c32")
	colPrimaryTxt = ui.Hex("#102235")
	shadowCard    = ui.RGBA(0, 0, 0, 0.12)
)

// brandColor 给每个翻译服务一个品牌色。

func (a *app) windowTheme() *ui.Theme {
	t := ui.DarkTheme()
	if a.light {
		t = ui.LightTheme()
	}
	t.Background = colBg
	t.Surface = colCard
	t.SurfaceHover = colBgHover
	t.SurfacePressed = colBgSoft
	t.Border = colLine
	t.Text = colText
	t.TextMuted = colTextMuted
	t.Accent = colAccent
	t.InactiveAccent = colAccent
	t.AccentHover = colAccentStr
	t.AccentPressed = colAccent
	t.AccentText = colPrimaryTxt
	t.Danger = colDanger
	t.Success = colSuccess
	t.Selection = ui.RGBA(52, 144, 246, 0.30)
	t.Focus = colAccent
	t.Radius = 10
	t.Spacing = 4
	return t
}

// MyGo 在主线程同步构建窗口。离开视图即恢复色板，避免影响截图工具栏等独立视图。
func (a *app) usePalette() func() {
	if !a.light {
		return func() {}
	}
	bg, elevated, soft, hover := colBg, colBgElevated, colBgSoft, colBgHover
	line, strong := colLine, colLineStrong
	text, secondary, muted := colText, colTextSoft, colTextMuted
	accent, tint, highlight := colAccent, colAccentSoft, colAccentStr
	danger, success, primary, card, shadow := colDanger, colSuccess, colPrimaryTxt, colCard, shadowCard
	colBg, colBgElevated, colBgSoft, colBgHover = ui.Hex("#ffffff"), ui.Hex("#f1f5fa"), ui.Hex("#eaf0f6"), ui.Hex("#dee7f2")
	colLine, colLineStrong = ui.Hex("#dfe6ee"), ui.Hex("#c2cdda")
	colText, colTextSoft, colTextMuted = ui.Hex("#19273c"), ui.Hex("#42546b"), ui.Hex("#596b81")
	colAccent, colAccentSoft, colAccentStr = ui.Hex("#2067d8"), ui.Hex("#e5efff"), ui.Hex("#185abc")
	colDanger, colSuccess, colPrimaryTxt, colCard, shadowCard = ui.Hex("#c92a2a"), ui.Hex("#147246"), ui.Hex("#ffffff"), ui.Hex("#f7f8fa"), ui.RGBA(0, 0, 0, 0.06)
	return func() {
		colBg, colBgElevated, colBgSoft, colBgHover = bg, elevated, soft, hover
		colLine, colLineStrong = line, strong
		colText, colTextSoft, colTextMuted = text, secondary, muted
		colAccent, colAccentSoft, colAccentStr = accent, tint, highlight
		colDanger, colSuccess, colPrimaryTxt, colCard, shadowCard = danger, success, primary, card, shadow
	}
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

var folderIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h5l2 2h7a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg>`))
