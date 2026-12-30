package main

import (
	"encoding/json"
	"time"
)

// 只传输请求所需字段。切换原文或重试后，旧任务返回的数据不能覆盖当前结果。
type pendingAI struct {
	ID, Text, Target, SupplierID, Model string
	Proxy                               bool
	index                               int
	key                                 translationKey
	start                               time.Time
}

func (s *translationSession) receiveAI(data json.RawMessage) {
	q := s.ai
	if q == nil || len(data) == 0 {
		return
	}
	var r struct {
		ID, Text, Error string
		Done            bool
	}
	if json.Unmarshal(data, &r) != nil || q.ID != r.ID {
		return
	}
	result := &s.results[q.index]
	result.Text, result.Err, result.Loading = r.Text, r.Error, !r.Done
	if r.Done {
		result.ElapsedMS = time.Since(q.start).Milliseconds()
		s.remember(q.key, *result)
		s.ai = nil
	}
	s.fitHeight()
	s.refresh()
}
