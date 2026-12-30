package searchkit

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectAndWebSearch(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{"demo/.git", ".hidden/.git", "other", "demo/nested"} {
		if err := os.MkdirAll(filepath.Join(root, p), 0700); err != nil {
			t.Fatal(err)
		}
	}
	a := app{id: "fork"}
	cfg := config{Folders: []string{root}}
	r := a.search("", cfg)
	if len(r.Results) != 1 || r.Results[0].Title != "demo" || a.targets[r.Results[0].ID] != filepath.Join(root, "demo") {
		t.Fatal(r)
	}
	a = app{id: "web-search"}
	cfg = config{Engines: []engine{{"示例", "eg", "https://example.org/?q=%s", "eg"}, {"其他", "ot", "https://example.com/?q=%s", "ot"}}}
	r = a.search("eg a&b", cfg)
	if len(r.Results) != 1 || a.targets[r.Results[0].ID] != "https://example.org/?q=a%26b" {
		t.Fatal(r)
	}
	if validURL("file:///tmp/%s") {
		t.Fatal("不允许本地地址")
	}
}
