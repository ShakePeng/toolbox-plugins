package main

import (
	"context"
	"encoding/json"
	"github.com/ShakePeng/toolbox/sdk"
	"slices"
	"sync"
)

// 管道串行处理命令，网络请求在后台运行，避免阻塞窗口状态查询。
type translationJob struct {
	id     string
	cancel context.CancelFunc
	mu     sync.Mutex
	result translationProgress
}
type translationProgress struct {
	ID, Text, Error string
	Done            bool
}

func (j *translationJob) snapshot() translationProgress {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.result
}

func (a *app) translation(c sdk.Command, r *sdk.Reply) {
	var q struct {
		ID, SupplierID, Model, Text, Target string
		Proxy                               bool
	}
	if json.Unmarshal(c.Data, &q) != nil || q.ID == "" {
		r.Error = "无效的翻译请求"
		return
	}
	if c.Action == "translate" {
		var p Provider
		for _, s := range a.settings.AISuppliers {
			if s.Enabled && s.ID == q.SupplierID && slices.Contains(s.Models, q.Model) {
				p = Provider{BaseURL: s.BaseURL, Model: q.Model, Credentials: map[string]string{"apiKey": s.APIKey}}
				break
			}
		}
		if p.BaseURL == "" || p.Model == "" || p.Credentials["apiKey"] == "" {
			r.Error = "请检查 AI 供应商是否启用并配置了密钥和模型"
			return
		}
		if a.job != nil {
			a.job.cancel()
		}
		ctx, cancel := context.WithTimeout(context.Background(), translateTimeout)
		j := &translationJob{id: q.ID, cancel: cancel, result: translationProgress{ID: q.ID}}
		a.job = j
		go func() {
			defer cancel()
			out, err := translateOpenAI(ctx, translationClient(q.Proxy), p, q.Text, q.Target, func(text string) { j.mu.Lock(); j.result.Text = text; j.mu.Unlock() })
			j.mu.Lock()
			defer j.mu.Unlock()
			j.result.Done = true
			if err != nil {
				j.result.Error = "AI 翻译失败，请检查供应商配置和网络"
				j.result.Text = ""
			} else {
				j.result.Text = out.Text
			}
		}()
	}
	if a.job == nil || a.job.id != q.ID {
		r.Error = "翻译任务已结束"
		return
	}
	state := a.job.snapshot()
	r.Data, _ = json.Marshal(state)
	if state.Done {
		a.job = nil
	}
}
