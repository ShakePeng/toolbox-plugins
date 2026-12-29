package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShakePeng/toolbox-plugins/sdk"
)

func TestInit(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "my-plugin")
	if err := runInit([]string{"-name", "测试插件", dir}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m sdk.Manifest
	if err = json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if err = m.Validate(); err != nil {
		t.Fatal(err)
	}
	if m.ID != "my-plugin" || m.Name != "测试插件" || m.Keyword != "my-plugin" {
		t.Fatalf("生成清单不符：%+v", m)
	}
	for _, name := range []string{"mygo.json", "go.mod", "main.go", "CHANGELOG.md"} {
		if _, err = os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mod), sdkModule+" "+sdkVersion) {
		t.Fatalf("go.mod 缺少 SDK 依赖：%s", mod)
	}
	if err := runInit([]string{dir}); err == nil {
		t.Fatal("应拒绝非空目录")
	}
	if err := runInit([]string{filepath.Join(root, "Bad")}); err == nil {
		t.Fatal("应拒绝非法插件 ID")
	}
	if err := runInit([]string{filepath.Join(root, "x")}); err == nil {
		t.Fatal("应拒绝过短的触发词")
	}
}

func TestSourceDir(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if err := os.MkdirAll(filepath.Join(root, "plugins", "demo"), 0755); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, "plugins", "demo", "manifest.json")
	if err := os.WriteFile(manifest, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := sourceDir("demo")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "plugins", "demo"); got != want {
		t.Fatalf("得到 %s，期望 %s", got, want)
	}
	if _, err := sourceDir("missing"); err == nil {
		t.Fatal("应报告缺少 manifest.json")
	}
}

func TestHostDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := hostDir("")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(base, releaseHost, "dev-plugins"); dir != want {
		t.Fatalf("得到 %s，期望 %s", dir, want)
	}
	if err := os.MkdirAll(filepath.Join(base, devHost), 0700); err != nil {
		t.Fatal(err)
	}
	dir, err = hostDir("")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(base, devHost, "dev-plugins"); dir != want {
		t.Fatalf("存在开发版数据目录时应选开发版：得到 %s，期望 %s", dir, want)
	}
}

func TestEnableDisable(t *testing.T) {
	dir := t.TempDir()
	data, err := json.Marshal(sdk.Manifest{ID: "demo", Name: "示例", Keyword: "demo", APIVersion: sdk.APIVersion, Entry: "demo-1234567890123456789"})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "demo.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := setEnabled(dir, "demo", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "demo.disabled")); err != nil {
		t.Fatal(err)
	}
	if err := setEnabled(dir, "demo", true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "demo.disabled")); !os.IsNotExist(err) {
		t.Fatal("启用后应删除停用标记")
	}
}
