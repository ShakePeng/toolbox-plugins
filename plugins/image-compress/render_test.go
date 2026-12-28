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

	// 图片压缩是独立窗口，分别检查空态、混合队列和设置页。
	compressor := &imageCompressSession{app: newTestApp()}
	compressor.syncSettingDrafts()
	renderImageCompress("image_compress_empty.png", compressor)
	compressor.items = []*imageCompressItem{
		{ID: 1, SourcePath: "/tmp/example.png", Format: imageFormatPNG, OriginalSize: 240000, Data: make([]byte, 120000), Status: tinyDone, Selected: true},
		{ID: 2, SourcePath: "/tmp/photo.jpg", Format: imageFormatJPEG, OriginalSize: 180000, Status: tinyProcessing},
		{ID: 3, SourcePath: "/tmp/broken.webp", Format: imageFormatWebP, OriginalSize: 9000, Status: tinyError, Err: "读取图片失败"},
	}
	compressor.nextID = 3
	// 切到云端并配一把 Key，让标题栏的剩余额度也进快照。
	compressor.app.settings.ImageCompress.Engine = "tinypng"
	compressor.app.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "0123456789abcdef0123456789abcdef", Usage: 42}}
	renderImageCompress("image_compress_items.png", compressor)
	settings := &imageCompressSession{app: newTestApp(), settingsOpen: true}
	settings.syncSettingDrafts()
	renderImageCompress("image_compress_settings.png", settings)
	cloud := &imageCompressSession{app: newTestApp(), settingsOpen: true}
	cloud.app.settings.ImageCompress.Engine = "tinypng"
	cloud.app.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "0123456789abcdef0123456789abcdef", Usage: 42}}
	cloud.syncSettingDrafts()
	renderImageCompress("image_compress_settings_cloud.png", cloud)

}
func renderImageCompress(name string, s *imageCompressSession) {
	tt := ui.NewTester(s.view, 1000, 760)
	tt.Frame()
	img := tt.Image()
	if img == nil {
		panic("空快照：" + name)
	}
	f, err := os.Create(filepath.Join(os.TempDir(), "toolbox_render", name))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}
