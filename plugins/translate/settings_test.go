package main

import (
	"github.com/ShakePeng/toolbox/sdk"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestSettingsProviderFlow(t *testing.T) {
	a := &app{providers: defaultProviders(), langSel: langLabel("auto"), settings: Settings{TargetLang: "auto"}}
	a.trans = &translationSession{app: a}
	tt := ui.NewTester(a.settingsView, 560, 640)
	if !tt.HasText("翻译服务") || !tt.HasText("百度翻译") {
		t.Fatal("缺少服务列表")
	}
	if err := tt.Click("AI 翻译配置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.request != "suppliers" || !tt.HasText("保存并测试") {
		t.Fatal("未打开配置弹框")
	}
	a.handle(sdk.Command{Action: "status", Data: []byte(`{"Message":"未启动","Action":"调试官方插件"}`)})
	tt.Frame()
	if !tt.HasText("调试官方插件") {
		t.Fatal("缺少调试入口")
	}
	a.handle(sdk.Command{Action: "status", Data: []byte(`{"Suppliers":[{"ID":"s","Name":"示例","Models":["m"]}]}`)})
	tt.Frame()
	if !tt.HasText("管理供应商") || a.draft.Model != "m" {
		t.Fatal("未恢复供应商选择")
	}
}
