package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestChatCompletionsURL(t *testing.T) {
	urls := map[string]string{
		"http://localhost:8000/v1":                  "http://localhost:8000/v1/chat/completions",
		"http://localhost:8000/v1/":                 "http://localhost:8000/v1/chat/completions",
		"http://localhost:8000/v1/chat/completions": "http://localhost:8000/v1/chat/completions",
		"": "",
	}
	for in, want := range urls {
		if got := chatCompletionsURL(in); got != want {
			t.Errorf("chatCompletionsURL(%q) = %q，期望 %q", in, got, want)
		}
	}
}

func TestAIStreaming(t *testing.T) {
	first := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		io.WriteString(w, ": ping\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"你\"}}]}\n\n")
		w.(http.Flusher).Flush()
		select {
		case <-first:
		case <-r.Context().Done():
			return
		}
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"好\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	p := Provider{BaseURL: srv.URL, Model: "demo", Credentials: map[string]string{"apiKey": "test"}}
	got, err := translateOpenAI(ctx, srv.Client(), p, "hello", "zh-CN", func(part string) {
		if part == "你" {
			close(first)
		}
	})
	if err != nil || got.Text != "你好" {
		t.Fatalf("未收到完整译文 %+v", got)
	}
}

func TestAIStreamFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Stream bool }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		if body.Stream {
			http.Error(w, "stream unsupported", 400)
			return
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"你好"}}]}`)
	}))
	defer srv.Close()
	p := Provider{BaseURL: srv.URL, Credentials: map[string]string{"apiKey": "test"}}
	got, err := translateOpenAI(t.Context(), srv.Client(), p, "hello", "zh-CN", nil)
	if err != nil || got.Text != "你好" {
		t.Fatalf("回退失败 %v %v", got, err)
	}
}

func TestAIStreamInterrupted(t *testing.T) {
	for _, data := range []string{
		`data: {"choices":[{"delta":{"content":"半句"}}]}`,
		`data: {"choices":[{"delta":{"content":"半句"},"finish_reason":"length"}]}`,
		"data: [DONE]",
	} {
		if _, err := readTranslationStream(strings.NewReader(data), nil); err == nil {
			t.Error("不完整的译文应报错")
		}
	}
}
