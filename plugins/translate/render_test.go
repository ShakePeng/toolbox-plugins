package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestRenderSnapshots 是开发用辅助：把各页面在不同窗口宽度下渲染成 PNG，方便核对响应式。
// 仅在设置 RENDER=1 时运行：
//
//	RENDER=1 go test -run TestRenderSnapshots -v
func TestRenderSnapshots(t *testing.T) {
	if os.Getenv("RENDER") == "" {
		t.Skip("set RENDER=1 to render snapshots")
	}
	outDir := filepath.Join(os.TempDir(), "toolbox_render")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// 划词翻译浮窗（极简聚焦布局）：深色、浅色、编辑态、加载/报错混排。
	renderTranslation := func(name string, s *translationSession) {
		tt := ui.NewTester(s.view, translationWidth, s.estimatedHeight())
		tt.Frame()
		img := tt.Image()
		if img == nil {
			panic("空快照：" + name)
		}
		f, err := os.Create(filepath.Join(outDir, name))
		if err != nil {
			panic(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			panic(err)
		}
		t.Logf("wrote %s (%dx%d)", name, translationWidth, s.estimatedHeight())
	}
	transResults := []translationResult{
		{ProviderID: "ai", Name: "AI 翻译", Kind: "openai-compatible", Model: "gpt-4o-mini", Text: "当外部依赖出现故障时，优雅降级能够让界面保持可用状态。", Detected: "en", Cached: true},
		{ProviderID: "google", Name: "Google 翻译", Kind: "google", Text: "当外部依赖项发生故障时，优雅降级可确保用户界面保持可用。", Detected: "en", ElapsedMS: 215},
		{ProviderID: "baidu", Name: "百度翻译", Kind: "baidu", Text: "当外部依赖失败时，优雅降级可以使界面保持可用。", Detected: "en", ElapsedMS: 168},
	}
	transDark := &translationSession{
		app:     newTestApp(),
		source:  "Graceful degradation keeps the UI usable when an external dependency fails.",
		pref:    "auto",
		target:  "zh-CN",
		results: transResults,
	}
	renderTranslation("translation_dark.png", transDark)

	transLightApp := newTestApp()
	transLightApp.settings.LightTheme = true
	transLight := &translationSession{
		app:     transLightApp,
		source:  "Graceful degradation keeps the UI usable when an external dependency fails.",
		pref:    "auto",
		target:  "zh-CN",
		results: transResults,
	}
	renderTranslation("translation_light.png", transLight)

	transEdit := &translationSession{
		app:        newTestApp(),
		source:     "Hold Shift while dragging to snap along the axis.",
		sourceEdit: "Hold Shift while dragging to snap along the axis.",
		editing:    true,
		pref:       "auto",
		target:     "zh-CN",
		results: []translationResult{
			{ProviderID: "ai", Name: "AI 翻译", Kind: "openai-compatible", Model: "gpt-4o-mini", Text: "拖动时按住 Shift 键，可沿坐标轴自动对齐吸附。", Detected: "en", ElapsedMS: 480},
		},
	}
	renderTranslation("translation_edit.png", transEdit)

	transMixed := &translationSession{
		app:    newTestApp(),
		source: "Zero-allocation parsing reduces GC pressure on hot paths.",
		pref:   "auto",
		target: "zh-CN",
		results: []translationResult{
			{ProviderID: "ai", Name: "AI 翻译", Kind: "openai-compatible", Model: "gpt-4o-mini", Text: "零分配解析可以有效降低热路径上的垃圾回收……", Detected: "en", Loading: true},
			{ProviderID: "google", Name: "Google 翻译", Kind: "google", Err: "请求超时（15s），请检查代理或网络设置"},
			{ProviderID: "baidu", Name: "百度翻译", Kind: "baidu", Text: "零分配解析降低了热路径上的 GC 压力。", Detected: "en", ElapsedMS: 154},
		},
	}
	renderTranslation("translation_mixed.png", transMixed)
}
