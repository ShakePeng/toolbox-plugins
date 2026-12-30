package main

import (
	"context"
	"encoding/json"
	"github.com/ShakePeng/toolbox/sdk"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func defaultProviders() []Provider {
	return []Provider{
		{
			ID:          "baidu",
			Name:        "百度翻译",
			Kind:        "baidu",
			Description: "百度翻译开放平台，适合中文语境。",
			Credentials: map[string]string{},
		},
		{
			ID:          "google",
			Name:        "Google 翻译",
			Kind:        "google",
			Description: "Google Cloud Translation，支持按需启用系统代理。",
			Credentials: map[string]string{},
		},
		{
			ID:          "openai",
			Name:        "AI 翻译",
			Kind:        "openai-compatible",
			Description: "选择 AI 供应商中已启用的模型进行翻译。",
			Credentials: map[string]string{},
		},
	}
}

type supplierInfo struct {
	ID, Name string
	Models   []string
}
type translationConfig struct {
	TargetLang string
	Providers  []Provider
}

func (a *app) loadConfig(c sdk.Command) error {
	if a.configPath != "" {
		return nil
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, "translation.json")
	cfg := translationConfig{TargetLang: "auto"}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if len(c.Args) > 1 {
			cfg.TargetLang = c.Args[1]
		}
		err = nil
		if len(c.Data) > 0 {
			err = json.Unmarshal(c.Data, &cfg.Providers)
		}
	} else if err == nil {
		err = json.Unmarshal(data, &cfg)
	}
	if err != nil {
		return err
	}
	a.providers = defaultProviders()
	for i, p := range a.providers {
		for _, old := range cfg.Providers {
			if old.ID != p.ID {
				continue
			}
			old.Name = p.Name
			old.Kind = p.Kind
			if old.Kind == "openai-compatible" {
				old.BaseURL = ""
				old.Credentials = nil
				old.Configured = old.SupplierID != "" && old.Model != ""
			}
			a.providers[i] = old
			break
		}
	}
	a.settings.TargetLang = cfg.TargetLang
	a.configPath = path
	return nil
}
func (a *app) showSettings() {
	if a.configWindow == nil {
		a.configWindow = mygo.NewWindow(mygo.WindowOptions{Title: "划词翻译设置", Width: 560, Height: 520, MinWidth: 550, MinHeight: 420, Hidden: true, Content: ui.View(a.settingsView)})
		a.configWindow.OnClose(func(e *mygo.CloseEvent) {
			if !a.quitting {
				e.PreventDefault()
				a.draft = nil
				a.request = ""
				a.configWindow.Hide()
			}
		})
	}
	if !a.configWindow.IsVisible() {
		a.langSel = langLabel(a.settings.TargetLang)
		a.draft = nil
	}
	a.configWindow.Show()
	a.configWindow.Focus()
}
func (a *app) persist() error {
	data, err := json.Marshal(translationConfig{a.settings.TargetLang, a.providers})
	if err != nil {
		return err
	}
	if err = os.WriteFile(a.configPath+".tmp", data, 0600); err != nil {
		return err
	}
	return os.Rename(a.configPath+".tmp", a.configPath)
}
func (a *app) afterProviderChange() {
	if err := a.persist(); err != nil {
		a.toast("保存失败：" + err.Error())
	}
}
func (a *app) settingsView(c *ui.Context) {
	defer a.usePalette()()
	ui.Themed(c, a.windowTheme()).Fill().Children(func() {
		ui.Column(c).Fill().Background(colBg).Padding(20).Children(func() {
			ui.Scroll(c).Grow(1).Children(func() { ui.Column(c).Children(func() { a.langSelect(c); a.providerList(c) }) })
			if a.toastMsg != "" {
				ui.Text(c, a.toastMsg).FontSize(13).TextColor(colTextSoft).Padding(10).Background(colBgSoft).Radius(10)
			}
		})
		a.providerModal(c)
	})
}
func (a *app) loadSuppliers(d *providerDraft) {
	d.loading = true
	d.loadErr = ""
	a.request = "suppliers"
}
func (a *app) testAITranslation(p Provider) {
	a.toast("AI 翻译：正在测试连接…")
	a.test = &pendingAI{ID: sdk.NewTraceID(), SupplierID: p.SupplierID, Model: p.Model, Proxy: p.UseSystemProxy, Text: "hello", Target: "zh-CN"}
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

func iconTile(c *ui.Context, name string, size, radius float32, bg, fg ui.Color) {
	ui.Row(c).Size(size, size).Center().Radius(radius).Background(bg).Children(func() {
		ui.Icon(c, icon(name)).FontSize(size * 0.46).TextColor(fg)
	})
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
func (a *app) toast(msg string) {
	a.toastMsg = msg
	if a.configWindow == nil {
		return
	}
	time.AfterFunc(2600*time.Millisecond, func() {
		a.configWindow.Update(func() {
			if a.toastMsg == msg {
				a.toastMsg = ""
			}
		})
	})
}
func settingsRow(c *ui.Context, label string, body func()) {
	ui.Row(c).MinHeight(54).AlignItems(ui.Center).Gap(8).BorderColor(colLine).BorderWidth(0, 0, 1, 0).Children(func() {
		ui.Text(c, label).FontSize(14).Grow(1)
		body()
	})
}
func (a *app) langSelect(c *ui.Context) {
	labels := make([]string, len(targetLangOptions))
	for i, o := range targetLangOptions {
		labels[i] = o.Label
	}
	settingsRow(c, "默认目标语言", func() {
		ui.Select(c, &a.langSel, labels).Width(150).Height(34).Label("默认目标语言")
	})
	if a.settings.TargetLang != langCode(a.langSel) {
		a.settings.TargetLang = langCode(a.langSel)
		// 页面不再提供手动保存按钮，语言切换后立即落盘。
		if err := a.persist(); err != nil {
			a.toast("保存失败：" + err.Error())
		}
	}
}
func (a *app) providerList(c *ui.Context) {
	ui.Text(c, "翻译服务").FontSize(13).TextColor(colTextMuted).Margin(16, 0, 4, 0)
	for i := range a.providers {
		p := &a.providers[i]
		ui.Row(c.Key("translation-"+p.Kind)).MinHeight(61).Gap(12).AlignItems(ui.Center).BorderColor(colLine).BorderWidth(0, 0, 1, 0).Children(func() {
			ui.Row(c).Size(32, 32).Center().Radius(9).Background(ui.Hex("#f4f4f6")).Children(func() {
				ui.Icon(c, providerIcon(p.Kind)).FontSize(19).TextColor(brandColor(p.Kind))
			})
			ui.Column(c).Grow(1).Gap(4).Children(func() {
				ui.Text(c, p.Name).FontSize(14).Bold()
				state, proxy := "待配置", "直连"
				if p.Configured {
					state = "已配置"
				}
				if p.UseSystemProxy {
					proxy = "系统代理"
				}
				ui.Text(c, state+"  ·  "+proxy).FontSize(12).TextColor(colTextMuted)
			})
			if ghostBtn(c, "配置").Label(p.Name+"配置").TextColor(colAccentStr).Border(0, ui.Transparent).Clicked() {
				a.openProvider(i)
			}
			if ui.Switch(c, &p.Enabled).Label(p.Name + "启用").Changed() {
				a.afterProviderChange()
			}
		})
	}
}
func (a *app) testProvider(idx int) {
	if idx < 0 || idx >= len(a.providers) {
		return
	}
	p := a.providers[idx]
	if p.Kind == "openai-compatible" {
		a.testAITranslation(p)
		return
	}
	a.toast(p.Name + "：正在测试连接…")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), translateTimeout)
		defer cancel()
		client := translationClient(p.UseSystemProxy)

		// 用一段英文探测，自动目标语言会把它译成中文。
		_, err := translateWith(ctx, client, p, "hello", resolveTargetLang("auto", "hello"), nil)

		if a.configWindow == nil {
			return
		}
		a.configWindow.Update(func() {
			if err != nil {
				a.toast(p.Name + "：测试失败 - " + err.Error())
				return
			}
			a.toast(p.Name + "：连接正常，翻译可用")
		})
	}()
}
func requiredCredentialKeys(kind string) []string {
	switch kind {
	case "baidu":
		return []string{"appId", "secret"}
	case "google":
		return []string{"apiKey"}
	case "openai-compatible":
		return []string{"apiKey"}
	}
	return nil
}
func providerConfigured(p Provider) bool {
	// AI 翻译的地址和密钥来自 AI 供应商，只需要选好供应商和模型。
	if p.Kind == "openai-compatible" {
		return strings.TrimSpace(p.SupplierID) != "" && strings.TrimSpace(p.Model) != ""
	}
	keys := requiredCredentialKeys(p.Kind)
	if len(keys) == 0 {
		return false
	}
	for _, k := range keys {
		if p.Credentials[k] == "" {
			return false
		}
	}
	return true
}
