package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestImageCompressWindowEmptyAndSettings(t *testing.T) {
	a := newTestApp()
	a.configPath = filepath.Join(t.TempDir(), "config.json")
	s := &imageCompressSession{app: a}
	s.syncSettingDrafts()
	tt := ui.NewTester(s.view, 1000, 760)
	tt.Frame()
	for _, text := range []string{"图片压缩", "压缩队列", "把图片拖到这里", "选择图片", "开始压缩", "一键覆盖", "本地压缩", "TinyPNG 云"} {
		if !tt.HasText(text) {
			t.Errorf("空态缺少 %q：%q", text, tt.Texts())
		}
	}
	if tt.HasText("返回压缩") {
		t.Fatal("设置改成弹框后不应再有「返回压缩」按钮")
	}
	if err := tt.Click("压缩设置"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("PNG 优化级别（0–6）") || !tt.HasText("JPEG 质量（1–100）") || !tt.HasText("最长边像素（0 不限制）") {
		t.Fatalf("设置弹框内容不完整：%q", tt.Texts())
	}
	if tt.HasText("保存 PNG 设置") {
		t.Fatal("设置应即时保存，不应出现单独保存按钮")
	}
	// 弹框右上角的图标是唯一显式关闭入口，关闭后回到工具页。
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("PNG 优化级别（0–6）") {
		t.Fatalf("关闭弹框后设置内容应消失：%q", tt.Texts())
	}
}

func TestImageCompressWindowMixedItems(t *testing.T) {
	a := newTestApp()
	s := &imageCompressSession{
		app: a, nextID: 2,
		items: []*imageCompressItem{
			{ID: 1, SourcePath: "/tmp/done.png", Format: imageFormatPNG, OriginalSize: 2000, Data: []byte("small"), Status: tinyDone, Selected: true},
			{ID: 2, SourcePath: "/tmp/bad.jpg", Format: imageFormatJPEG, OriginalSize: 100, Status: tinyError, Err: "读取图片失败"},
		},
	}
	tt := ui.NewTester(s.view, 1000, 760)
	tt.Frame()
	// 行内操作已改成图标按钮，文字不再出现在界面里，改由 Tooltip 承担说明。
	for _, text := range []string{"done.png", "减少 99%", "bad.jpg", "读取图片失败", "已完成 1/2", "一键覆盖"} {
		if !tt.HasText(text) {
			t.Errorf("列表缺少 %q：%q", text, tt.Texts())
		}
	}
}

// 压缩中的卡片不能整块没按钮：执行位保留一个禁用的占位，「移除」仍然可用。
func TestImageCompressProcessingItemKeepsButtons(t *testing.T) {
	a := newTestApp()
	s := &imageCompressSession{
		app: a,
		items: []*imageCompressItem{
			{ID: 1, SourcePath: "/tmp/busy.png", Format: imageFormatPNG, OriginalSize: 2000, Status: tinyProcessing},
		},
	}
	tt := ui.NewTester(s.view, 1000, 760)
	tt.Frame()
	if !tt.HasText("正在压缩…") {
		t.Fatalf("压缩中状态文案缺失：%q", tt.Texts())
	}
	// 占位按钮只负责占位，点了不会改变状态（Tester 对禁用按钮不报错，看状态更可靠）。
	if err := tt.Click("压缩中"); err != nil {
		t.Fatalf("占位按钮应当可以命中：%v", err)
	}
	if s.items[0].Status != tinyProcessing {
		t.Fatalf("点占位按钮不应改变状态：%v", s.items[0].Status)
	}
	if err := tt.Click("移除"); err != nil {
		t.Fatalf("压缩中的卡片也应能点「移除」：%v", err)
	}
	if len(s.items) != 0 {
		t.Fatalf("点击移除后队列应为空：%+v", s.items)
	}
}

func TestImageCompressTinyPNGSettings(t *testing.T) {
	a := newTestApp()
	a.configPath = filepath.Join(t.TempDir(), "config.json")
	a.settings.ImageCompress.Engine = "tinypng"
	a.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "test-key-12345678", Usage: 42}}
	s := &imageCompressSession{app: a, settingsOpen: true}
	s.syncSettingDrafts()
	tt := ui.NewTester(s.view, 1000, 760)
	tt.Frame()
	if !tt.HasText("本月已用 42/500") || tt.HasText("PNG 优化级别（0–6）") {
		t.Fatalf("云端设置展示不正确：%q", tt.Texts())
	}
	if tt.HasText("TinyPNG API Key") || tt.HasText("最长边像素（0 不限制）") {
		t.Fatalf("云端设置不应再出现额外的标题或最长边字段：%q", tt.Texts())
	}
	if tt.HasText("12345678") {
		t.Fatal("界面不能展示完整 API Key")
	}
	if !tt.HasText("额度刷新间隔（小时，0 关闭）") || !tt.HasText("同时压缩张数（1–6）") {
		t.Fatalf("云端设置应包含并发张数与额度刷新间隔：%q", tt.Texts())
	}
}

func TestImageCompressHeaderQuotaAndEngineOrder(t *testing.T) {
	a := newTestApp()
	a.settings.ImageCompress.Engine = "tinypng"
	a.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "test-key-12345678", Usage: 42}}
	tt := ui.NewTester((&imageCompressSession{app: a}).view, 1000, 760)
	tt.Frame()
	if !tt.HasText("本月剩余 458 次") {
		t.Fatalf("云端模式应显示剩余额度：%q", tt.Texts())
	}
	texts := tt.Texts()
	cloud, local := -1, -1
	for i, text := range texts {
		switch text {
		case "TinyPNG 云":
			cloud = i
		case "本地压缩":
			local = i
		}
	}
	if cloud < 0 || local < 0 || cloud > local {
		t.Fatalf("TinyPNG 云应排在本地压缩前面：%q", texts)
	}

	a.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "test-key-12345678", Usage: tinyPNGFreeQuota}}
	tt = ui.NewTester((&imageCompressSession{app: a}).view, 1000, 760)
	tt.Frame()
	if !tt.HasText("本月额度已用完") || tt.HasText("本月剩余 0 次") {
		t.Fatalf("额度用完后应只提示已用完：%q", tt.Texts())
	}

	a.settings.ImageCompress.TinyPNGKeys = nil
	tt = ui.NewTester((&imageCompressSession{app: a}).view, 1000, 760)
	tt.Frame()
	if tt.HasText("本月剩余 500 次") {
		t.Fatalf("没有 Key 时不应显示额度：%q", tt.Texts())
	}

	// 切回本地引擎：Key 还在，但额度跟本地压缩无关，不该占标题栏。
	a.settings.ImageCompress.Engine = "local"
	a.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "test-key-12345678", Usage: 42}}
	tt = ui.NewTester((&imageCompressSession{app: a}).view, 1000, 760)
	tt.Frame()
	if tt.HasText("本月剩余 458 次") {
		t.Fatalf("本地模式不应显示云端额度：%q", tt.Texts())
	}
}

func TestImageCompressSelectionWaitsForManualStart(t *testing.T) {
	a := newTestApp()
	s := &imageCompressSession{app: a}
	path := filepath.Join(t.TempDir(), "waiting.png")
	if err := os.WriteFile(path, testImageBytes(t, imageFormatPNG, 24, 24), 0o600); err != nil {
		t.Fatal(err)
	}
	s.addPaths([]string{path})
	if len(s.items) != 1 || s.items[0].Status != tinyPending || s.running {
		t.Fatalf("选图后应只进入等待队列，实际 %+v，running=%v", s.items, s.running)
	}
	tt := ui.NewTester(s.view, 1000, 760)
	tt.Frame()
	for _, text := range []string{"waiting.png", "等待压缩", "开始压缩", "1 张等待压缩"} {
		if !tt.HasText(text) {
			t.Errorf("待压缩状态缺少 %q：%q", text, tt.Texts())
		}
	}
}

func TestImageCompressManualBatchAndSingleStart(t *testing.T) {
	a := newTestApp()
	a.settings.ImageCompress.Engine = "tinypng"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &imageCompressSession{app: a, ctx: ctx, items: []*imageCompressItem{
		{ID: 1, SourcePath: "/tmp/a.png", Status: tinyPending},
		{ID: 2, SourcePath: "/tmp/b.png", Status: tinyPending},
	}}
	s.startOne(1)
	if s.items[0].Status != tinyError || s.items[1].Status != tinyPending {
		t.Fatalf("单张启动不应连带处理其他等待项：%+v", s.items)
	}
	s.startAll()
	if s.items[1].Status != tinyError || s.running {
		t.Fatalf("批量启动应处理剩余等待项，并在缺少 Key 时停止：%+v", s.items)
	}
}

// probeEngine 记录同时进行的压缩数。gate > 0 时会挂起请求，直到同时挂起的
// 数量达到 gate 才一起放行——串行实现永远等不到这一步，只会超时。
type probeEngine struct {
	mu     sync.Mutex
	active int
	peak   int
	calls  int
	gate   int
	delay  time.Duration
	open   chan struct{}
	data   []byte
}

func (e *probeEngine) Compress(ctx context.Context, input []byte, format string, opts imageCompressOptions) (imageCompressResult, error) {
	e.mu.Lock()
	e.active++
	e.calls++
	if e.active > e.peak {
		e.peak = e.active
	}
	if e.gate > 0 && e.active == e.gate {
		close(e.open)
	}
	e.mu.Unlock()
	if e.gate > 0 {
		select {
		case <-e.open:
		case <-time.After(3 * time.Second):
		}
	} else if e.delay > 0 {
		time.Sleep(e.delay)
	}
	e.mu.Lock()
	e.active--
	e.mu.Unlock()
	return imageCompressResult{Data: e.data, Width: 24, Height: 24, KeyIndex: -1}, nil
}

func (e *probeEngine) peakCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.peak
}

func (e *probeEngine) callCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.calls
}

// runBatch 启动批量并在测试协程里代替主线程消费回调，直到批次结束。
func runBatch(t *testing.T, s *imageCompressSession) {
	t.Helper()
	s.startAll()
	drainUntilIdle(t, s)
}

// drainUntilIdle 在测试协程里代替主线程消费回调，直到没有在飞的压缩。
func drainUntilIdle(t *testing.T, s *imageCompressSession) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		s.drainDispatch()
		if !s.running && s.inflight == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("批量没有在超时内跑完：running=%v inflight=%d", s.running, s.inflight)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func newBatchSession(t *testing.T, a *app, count int) *imageCompressSession {
	t.Helper()
	data := testImageBytes(t, imageFormatPNG, 24, 24)
	dir := t.TempDir()
	items := make([]*imageCompressItem, 0, count)
	for i := 0; i < count; i++ {
		path := filepath.Join(dir, fmt.Sprintf("shot-%d.png", i))
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		items = append(items, &imageCompressItem{ID: i + 1, SourcePath: path, Format: imageFormatPNG, Status: tinyPending})
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return &imageCompressSession{app: a, ctx: ctx, items: items}
}

// 云端批量应并发上传：串行时批量耗时随张数线性增长。
func TestImageCompressCloudBatchRunsConcurrently(t *testing.T) {
	a := newTestApp()
	a.settings.ImageCompress.Engine = "tinypng"
	a.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "test-key-12345678"}}
	s := newBatchSession(t, a, 5)

	engine := &probeEngine{gate: defaultCloudConcurrency, open: make(chan struct{}), data: testImageBytes(t, imageFormatPNG, 24, 24)}
	restore := newCompressEngine
	newCompressEngine = func(string, []TinyPNGKey) imageCompressEngine { return engine }
	defer func() { newCompressEngine = restore }()

	runBatch(t, s)
	if got := engine.peakCount(); got < 2 {
		t.Fatalf("云端批量应并发上传，实际同时最多 %d 张", got)
	}
	for _, item := range s.items {
		if item.Status != tinyDone {
			t.Fatalf("批量结束后应全部完成：%+v", item)
		}
	}
}

// 本地压缩是纯 CPU，仍然保持串行，避免和界面抢核。
func TestImageCompressLocalBatchStaysSerial(t *testing.T) {
	a := newTestApp()
	a.settings.ImageCompress.Engine = "local"
	s := newBatchSession(t, a, 3)

	engine := &probeEngine{delay: 20 * time.Millisecond, data: testImageBytes(t, imageFormatPNG, 24, 24)}
	restore := newCompressEngine
	newCompressEngine = func(string, []TinyPNGKey) imageCompressEngine { return engine }
	defer func() { newCompressEngine = restore }()

	runBatch(t, s)
	if got := engine.peakCount(); got != 1 {
		t.Fatalf("本地批量应保持串行，实际同时 %d 张", got)
	}
}

// scriptedUsageEngine 按顺序回传服务端用量，模拟并发下乱序返回的 Compression-Count。
type scriptedUsageEngine struct {
	data   []byte
	usages []int
	mu     sync.Mutex
	calls  int
}

func (e *scriptedUsageEngine) Compress(context.Context, []byte, string, imageCompressOptions) (imageCompressResult, error) {
	e.mu.Lock()
	usage := e.usages[len(e.usages)-1]
	if e.calls < len(e.usages) {
		usage = e.usages[e.calls]
	}
	e.calls++
	e.mu.Unlock()
	return imageCompressResult{Data: e.data, Width: 24, Height: 24, KeyIndex: 0, Usage: usage}, nil
}

// 并发下服务端回传的用量会乱序，落盘的必须是最大值，不能被旧值拉回去。
func TestImageCompressUsageKeepsHighestCount(t *testing.T) {
	a := newTestApp()
	a.configPath = filepath.Join(t.TempDir(), "config.json")
	a.settings.ImageCompress.Engine = "tinypng"
	a.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{
		{Key: "app-key", Usage: 12, UsageMonth: time.Now().Format("2006-01")},
	}
	s := newBatchSession(t, a, 4)

	engine := &scriptedUsageEngine{
		data:   testImageBytes(t, imageFormatPNG, 24, 24),
		usages: []int{13, 14, 13, 12}, // 后回来的响应带着更早的计数
	}
	restore := newCompressEngine
	newCompressEngine = func(string, []TinyPNGKey) imageCompressEngine { return engine }
	defer func() { newCompressEngine = restore }()

	runBatch(t, s)
	if got := a.settings.ImageCompress.TinyPNGKeys[0].Usage; got != 14 {
		t.Fatalf("用量应保留服务端最大值 14，实际 %d", got)
	}
}

// bumpTinyPNGUsage 以服务端计数为准：压不动的图不计费，本地不能自己加；
// 只做「不后退」合并，跨月清零。
func TestTinyPNGUsageAccounting(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	key := TinyPNGKey{Key: "k", Usage: 12, UsageMonth: "2026-12"}
	bumpTinyPNGUsage(&key, 13, now)
	bumpTinyPNGUsage(&key, 13, now) // 同一计数重复回传（压不动 / 8 小时内重复上传）
	if key.Usage != 13 {
		t.Fatalf("用量应等于服务端计数 13，实际 %d", key.Usage)
	}
	bumpTinyPNGUsage(&key, 12, now) // 乱序回来的旧值不能把计数拉回去
	if key.Usage != 13 {
		t.Fatalf("旧值不应覆盖，实际 %d", key.Usage)
	}
	bumpTinyPNGUsage(&key, 40, now)
	if key.Usage != 40 {
		t.Fatalf("服务端更高时应跟到 40，实际 %d", key.Usage)
	}
	bumpTinyPNGUsage(&key, 0, time.Date(2027, 1, 2, 9, 0, 0, 0, time.Local))
	if key.Usage != 0 || key.UsageMonth != "2027-01" {
		t.Fatalf("跨月应清零，实际 %+v", key)
	}
	// 老配置没有月份，且本地存着偏大的旧值：服务端计数更可信。
	legacy := TinyPNGKey{Key: "old", Usage: 480}
	bumpTinyPNGUsage(&legacy, 17, now)
	if legacy.Usage != 17 || legacy.UsageMonth != "2026-12" {
		t.Fatalf("老配置应对齐服务端计数，实际 %+v", legacy)
	}
}

// 全部完成后「开始压缩」还能再点一次：切引擎或改完参数不满意想重压，不该逼用户重新选图。
func TestImageCompressStartAgainRecompressesDoneItems(t *testing.T) {
	a := newTestApp()
	a.settings.ImageCompress.Engine = "local"
	s := newBatchSession(t, a, 2)

	engine := &probeEngine{delay: time.Millisecond, data: testImageBytes(t, imageFormatPNG, 24, 24)}
	restore := newCompressEngine
	newCompressEngine = func(string, []TinyPNGKey) imageCompressEngine { return engine }
	defer func() { newCompressEngine = restore }()

	runBatch(t, s)
	if got := engine.callCount(); got != 2 {
		t.Fatalf("首次批量应压 2 张，实际 %d 次", got)
	}

	// 换引擎后点标题栏的「开始压缩」：已完成的两张都要重新进入队列。
	a.settings.ImageCompress.Engine = "tinypng"
	a.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "app-key"}}
	tt := ui.NewTester(s.view, 1000, 760)
	tt.Frame()
	if err := tt.Click("开始压缩"); err != nil {
		t.Fatalf("全部完成后「开始压缩」应仍可点击：%v", err)
	}
	drainUntilIdle(t, s)
	if got := engine.callCount(); got != 4 {
		t.Fatalf("再次开始压缩应把 2 张重压一遍，累计 %d 次", got)
	}
	for _, item := range s.items {
		if item.Status != tinyDone || len(item.Data) == 0 {
			t.Fatalf("重压结束后应回到已完成并带结果：%+v", item)
		}
	}
}

// 并发张数来自配置：零值按默认，超出 1–6 的落到边界上。
func TestImageCompressCloudConcurrencyFromSettings(t *testing.T) {
	cases := []struct {
		value int
		want  int
	}{
		{0, defaultCloudConcurrency},
		{-3, defaultCloudConcurrency},
		{1, 1},
		{4, 4},
		{9, maxCloudConcurrency},
	}
	for _, tc := range cases {
		cfg := ImageCompressSettings{CloudConcurrency: tc.value}
		if got := cloudConcurrency(cfg); got != tc.want {
			t.Fatalf("CloudConcurrency=%d 应得到 %d，实际 %d", tc.value, tc.want, got)
		}
	}

	a := newTestApp()
	a.settings.ImageCompress.Engine = "tinypng"
	a.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "test-key-12345678"}}
	a.settings.ImageCompress.CloudConcurrency = 2
	s := newBatchSession(t, a, 4)

	engine := &probeEngine{gate: 5, open: make(chan struct{}), data: testImageBytes(t, imageFormatPNG, 24, 24)}
	restore := newCompressEngine
	newCompressEngine = func(string, []TinyPNGKey) imageCompressEngine { return engine }
	defer func() { newCompressEngine = restore }()

	runBatch(t, s)
	if got := engine.peakCount(); got != 2 {
		t.Fatalf("并发张数应听配置的 2，实际同时 %d 张", got)
	}
}

// 额度刷新只看「间隔是否过了」：间隔 0 关闭、本地模式不刷、没 Key 不刷、刚刷过不刷。
func TestImageCompressQuotaRefreshDue(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.Local)
	a := newTestApp()
	a.settings.ImageCompress.Engine = "tinypng"
	a.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "test-key-12345678"}}
	s := &imageCompressSession{app: a}

	a.settings.ImageCompress.QuotaRefreshHours = defaultQuotaRefreshHours
	if !s.quotaRefreshDue(now) {
		t.Fatal("从未刷新过时应立即刷新")
	}
	cfg := &a.settings.ImageCompress
	cfg.QuotaRefreshedAt = now.Add(-5 * time.Hour).Unix()
	if s.quotaRefreshDue(now) {
		t.Fatal("距上次刷新 5 小时，未到 6 小时间隔，不应刷新")
	}
	cfg.QuotaRefreshedAt = now.Add(-7 * time.Hour).Unix()
	if !s.quotaRefreshDue(now) {
		t.Fatal("距上次刷新 7 小时，超过间隔应刷新")
	}

	cfg.QuotaRefreshHours = 0
	if s.quotaRefreshDue(now) {
		t.Fatal("间隔填 0 表示关闭自动刷新")
	}
	cfg.QuotaRefreshHours = defaultQuotaRefreshHours
	cfg.Engine = "local"
	if s.quotaRefreshDue(now) {
		t.Fatal("本地模式不需要刷新云端额度")
	}
	cfg.Engine = "tinypng"
	cfg.TinyPNGKeys = nil
	if s.quotaRefreshDue(now) {
		t.Fatal("没有 Key 时不应刷新")
	}
}

// 探测结果要写到探测时实际使用的那把 Key 上，并记下刷新时间。
// 探测是权威值，本地数字偏高时要能被纠正（压缩响应的「取最大」不适用于这里）。
func TestImageCompressApplyProbedUsage(t *testing.T) {
	a := newTestApp()
	a.configPath = filepath.Join(t.TempDir(), "config.json")
	// 31 是 2.0.2 本地累加多记出来的数字，真实只有 18。
	a.settings.ImageCompress.TinyPNGKeys = []TinyPNGKey{{Key: "current-key", Usage: 31}}
	s := &imageCompressSession{app: a}

	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.Local)
	s.applyProbedUsage("current-key", 18, now)
	got := a.settings.ImageCompress
	if got.TinyPNGKeys[0].Usage != 18 {
		t.Fatalf("探测值应直接覆盖本地多记的数字，实际 %d", got.TinyPNGKeys[0].Usage)
	}
	if got.QuotaRefreshedAt != now.Unix() {
		t.Fatalf("应记下刷新时间，实际 %d", got.QuotaRefreshedAt)
	}

	// Key 已被换掉：旧账号的计数不能写到新 Key 上。
	s.applyProbedUsage("old-key", 99, now.Add(time.Hour))
	if got.TinyPNGKeys[0].Usage != 18 || got.QuotaRefreshedAt != now.Unix() {
		t.Fatalf("对不上的 Key 应直接丢弃：%+v", got)
	}
}

// 刷新间隔允许 0（关闭）和 1–720，其余输入保持原值。
func TestImageCompressSaveQuotaHours(t *testing.T) {
	a := newTestApp()
	a.configPath = filepath.Join(t.TempDir(), "config.json")
	a.settings.ImageCompress.QuotaRefreshHours = defaultQuotaRefreshHours
	s := &imageCompressSession{app: a}

	s.saveNumberSetting("12", "quotaHours")
	if got := a.settings.ImageCompress.QuotaRefreshHours; got != 12 {
		t.Fatalf("应保存 12，实际 %d", got)
	}
	s.saveNumberSetting("0", "quotaHours")
	if got := a.settings.ImageCompress.QuotaRefreshHours; got != 0 {
		t.Fatalf("0 应表示关闭，实际 %d", got)
	}
	for _, text := range []string{"-1", "721", "abc", ""} {
		s.saveNumberSetting(text, "quotaHours")
		if got := a.settings.ImageCompress.QuotaRefreshHours; got != 0 {
			t.Fatalf("非法输入 %q 不应改写配置，实际 %d", text, got)
		}
	}

	a.settings.ImageCompress.QuotaRefreshHours = 0
	s.syncSettingDrafts()
	if s.quotaRefreshText != "0" {
		t.Fatalf("关闭状态应回显 0，实际 %q", s.quotaRefreshText)
	}
}

// 没有已完成结果时「一键覆盖」只给提示，不进入确认流程。
func TestImageCompressOverwriteAllWithoutResults(t *testing.T) {
	a := newTestApp()
	s := &imageCompressSession{app: a, items: []*imageCompressItem{
		{ID: 1, SourcePath: "/tmp/a.png", Status: tinyPending},
	}}
	s.overwriteAll()
	if s.overwriting || s.notice != "没有可覆盖的已完成图片" {
		t.Fatalf("没有已完成图片时不应进入覆盖流程：overwriting=%v notice=%q", s.overwriting, s.notice)
	}
}

func newTestApp() *app {
	return &app{settings: Settings{ImageCompress: defaultImageCompressSettings()}}
}
func TestImageCompressPinToggle(t *testing.T) {
	s := &imageCompressSession{app: newTestApp()}
	tt := ui.NewTester(s.view, 1000, 760)
	if s.pinned {
		t.Fatal("默认不应置顶")
	}
	if err := tt.Click("窗口置顶"); err != nil || !s.pinned {
		t.Fatalf("开启置顶失败 %v", err)
	}
	if err := tt.Click("取消置顶"); err != nil || s.pinned {
		t.Fatalf("取消置顶失败 %v", err)
	}
}

// Finder/资源管理器选中的图片入队等待，非图片被拒并提示；不自动压缩。
func TestEnqueueFileManagerSelectionAddsQueuedImages(t *testing.T) {
	dir := t.TempDir()
	pngPath := filepath.Join(dir, "a.png")
	if err := os.WriteFile(pngPath, testImageBytes(t, imageFormatPNG, 24, 24), 0o644); err != nil {
		t.Fatal(err)
	}
	jpgPath := filepath.Join(dir, "b.jpg")
	if err := os.WriteFile(jpgPath, testImageBytes(t, imageFormatJPEG, 24, 24), 0o644); err != nil {
		t.Fatal(err)
	}
	txtPath := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(txtPath, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	subDir := filepath.Join(dir, "folder")
	if err := os.Mkdir(subDir, 0o755); err != nil {
		t.Fatal(err)
	}

	a := newTestApp()
	s := &imageCompressSession{app: a}
	a.compressor = s
	s.addPaths([]string{pngPath, jpgPath, txtPath, subDir})

	if len(s.items) != 2 {
		t.Fatalf("应入队 2 张图片，实际 %d", len(s.items))
	}
	for i, want := range []string{pngPath, jpgPath} {
		if s.items[i].SourcePath != want {
			t.Errorf("第 %d 项应为 %q，实际 %q", i, want, s.items[i].SourcePath)
		}
		if s.items[i].Status != tinyPending {
			t.Errorf("入队后应处于待压缩状态，实际 %q", s.items[i].Status)
		}
	}
	if s.running {
		t.Error("带入选中文件不应自动开始压缩")
	}
	if !strings.Contains(s.notice, "跳过 2") {
		t.Errorf("notice 应提示跳过 2 个非图片，实际 %q", s.notice)
	}
}

// 同一批选区重复带入时走 addPaths 去重；空选区静默返回，不写 notice。
func TestEnqueueFileManagerSelectionDedupAndEmpty(t *testing.T) {
	dir := t.TempDir()
	pngPath := filepath.Join(dir, "a.png")
	if err := os.WriteFile(pngPath, testImageBytes(t, imageFormatPNG, 24, 24), 0o644); err != nil {
		t.Fatal(err)
	}

	a := newTestApp()
	s := &imageCompressSession{app: a}
	a.compressor = s
	s.addPaths([]string{pngPath})
	s.notice = ""
	s.addPaths([]string{pngPath})

	if len(s.items) != 1 {
		t.Fatalf("重复带入同一文件应去重，实际 %d 项", len(s.items))
	}
	if s.notice != "" {
		t.Errorf("纯去重不应再写 notice，实际 %q", s.notice)
	}

	s.addPaths(nil)
	if len(s.items) != 1 || s.notice != "" {
		t.Errorf("空选区应静默退化，实际 %d 项 / notice %q", len(s.items), s.notice)
	}
}

func TestCompressorShutdown(t *testing.T) {
	a := newTestApp()
	ctx, cancel := context.WithCancel(t.Context())
	a.compressor = &imageCompressSession{ctx: ctx, cancel: cancel}
	a.shutdown()
	if ctx.Err() != context.Canceled {
		t.Fatal("退出时未取消压缩任务")
	}
}
