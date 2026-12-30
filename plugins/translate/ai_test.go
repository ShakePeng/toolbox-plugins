package main

import (
	"encoding/json"
	"testing"
)

func TestSupplierRelay(t *testing.T) {
	s := translationSession{source: "hello", target: "zh-CN", results: make([]translationResult, 1)}
	p := Provider{Kind: "openai-compatible", SupplierID: "demo", Model: "first"}
	s.request(0, p, false)
	if s.ai == nil || s.ai.Text != "hello" {
		t.Fatal("没有转发请求")
	}
	id := s.ai.ID
	send := func(done bool) {
		b, _ := json.Marshal(map[string]any{"ID": id, "Text": "你好", "Done": done})
		s.receiveAI(b)
	}
	send(false)
	if !s.results[0].Loading || s.results[0].Text != "你好" {
		t.Fatal("流式结果缺失")
	}
	s.request(0, p, true)
	send(true)
	if !s.results[0].Loading || s.ai == nil {
		t.Fatal("过期结果覆盖了重试")
	}
	id = s.ai.ID
	send(true)
	if s.results[0].Loading || s.ai != nil || s.results[0].Text != "你好" {
		t.Fatal("未正确结束")
	}
}
