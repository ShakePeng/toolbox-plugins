package main

import (
	"encoding/json"
	"github.com/ShakePeng/toolbox/sdk"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTranslationService(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture" || r.URL.Path != "/v1/chat/completions" {
			t.Error("服务认证或路径错误")
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"你好"}}]}`)
	}))
	defer srv.Close()
	a := &app{}
	a.settings.AISuppliers = []AISupplier{{ID: "test", Name: "示例", BaseURL: srv.URL + "/v1", APIKey: "fixture", Models: []string{"demo"}, Enabled: true}, {Name: "禁用"}}
	list := string(a.handle(sdk.Command{Action: "suppliers"}).Data)
	if !strings.Contains(list, "示例") || strings.Contains(list, "fixture") || strings.Contains(list, srv.URL) || strings.Contains(list, "禁用") {
		t.Fatal("供应商列表应只包含已启用服务的公开信息")
	}
	c := sdk.Command{Action: "translate", Data: json.RawMessage(`{"ID":"1","SupplierID":"test","Model":"demo","Text":"hello","Target":"zh-CN"}`)}
	r := a.handle(c)
	for deadline := time.Now().Add(3 * time.Second); ; {
		var result translationProgress
		if r.Error != "" || json.Unmarshal(r.Data, &result) != nil || result.ID != "1" {
			t.Fatal("处理翻译请求失败", r.Error)
		}
		if result.Done {
			if result.Text != "你好" {
				t.Fatal("翻译结果错误")
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("超时")
		}
		time.Sleep(10 * time.Millisecond)
		r = a.handle(sdk.Command{Action: "status", Data: json.RawMessage(`{"ID":"1"}`)})
	}
	a.settings.AISuppliers[0].Enabled = false
	if a.handle(c).Error == "" {
		t.Fatal("停用供应商后不应允许调用")
	}
}
