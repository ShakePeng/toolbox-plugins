package searchkit

import (
	"github.com/egoist/mygo/ui"
	"path/filepath"
	"testing"
)

func TestWebSettings(t *testing.T) {
	a := &app{id: "web-search", path: filepath.Join(t.TempDir(), "search.json")}
	tt := ui.NewTester(a.view, 630, 470)
	if err := tt.Click("添加 百度"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.saved.Engines) != 1 || a.saved.Engines[0].Command != "bd" {
		t.Fatal("添加预设未保存")
	}
	if err := tt.Click("清除百度触发词"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.saved.Engines[0].Command != "" || !tt.HasText("恢复默认") {
		t.Fatal("清除触发词未生效")
	}
}
