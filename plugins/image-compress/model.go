package main

// 云端批量同时压缩的张数：默认 3 张，实测 3 → 5 收益有限，再高容易撞 TinyPNG 限流。
const (
	defaultCloudConcurrency = 3
	minCloudConcurrency     = 1
	maxCloudConcurrency     = 6
)

// 云端额度刷新间隔（小时）：只在打开压缩窗口时检查，0 表示不自动刷新。
const (
	defaultQuotaRefreshHours = 6
	maxQuotaRefreshHours     = 720 // 30 天，足够填「一个月刷一次」又不会溢出
)

type TinyPNGKey struct {
	Key string `json:"key"`
	// Usage 是当月已用次数，取服务端 Compression-Count 的最大值：
	// 压不动的图和 8 小时内重复上传的图服务端都不计费，本地按张数累加会多记；
	// 并发时计数会乱序返回，所以只认更大的那个，不能用最后一条覆盖。
	Usage int `json:"usage"`
	// UsageMonth 是 Usage 对应的月份（yyyy-mm）。跨月要清零，否则用量会一直累加下去；
	// 老配置没有这个字段，第一次更新时按当月处理，保留已有的 Usage。
	UsageMonth string `json:"usageMonth"`
}

// ImageCompressSettings 是图片压缩工具的持久化参数。
type ImageCompressSettings struct {
	Enabled     bool         `json:"enabled"`
	Engine      string       `json:"engine"` // local | tinypng
	JPEGQuality int          `json:"jpegQuality"`
	WebPQuality int          `json:"webpQuality"`
	MaxEdge     int          `json:"maxEdge"`
	TinyPNGKeys []TinyPNGKey `json:"tinyPngKeys"`
	// Command 是启动器里的唤起触发词，输入「触发词 + 空格」不再进项目模式，
	// 直接回车也开压缩窗口；与其他内置触发词（内置命令、VS Code 等）冲突时
	// 保存会回退默认值 tiny。
	Command string `json:"command"`
	// PNGLevel 是 0–6 的 PNG 优化级别：0 不优化、6 压缩率最高但最慢。
	PNGLevel int `json:"pngLevel"`
	// PNGLossy 控制 PNG 有损量化：颜色数超过 256 时量化到 256 色索引色。
	// 默认开启，因为无损编码对设计稿切图几乎压不动，量化才是本地压缩的主要收益。
	PNGLossy bool `json:"pngLossy"`
	// CloudConcurrency 是云端批量同时压缩的张数；零值（老配置）按默认值处理。
	CloudConcurrency int `json:"cloudConcurrency"`
	// QuotaRefreshHours 是云端额度的自动刷新间隔（小时）：只在打开压缩窗口时检查一次，
	// 距上次刷新超过这个间隔才重新取；0 表示不自动刷新（这里 0 是合法值，不能当默认值）。
	QuotaRefreshHours int `json:"quotaRefreshHours"`
	// QuotaRefreshedAt 是上一次成功刷新额度的 Unix 秒。要落盘，重启后仍然遵守间隔；
	// 失败不写，否则一次网络故障会把间隔白挡几个小时。
	QuotaRefreshedAt int64 `json:"quotaRefreshedAt"`
	// LegacyPNGOptimize 是旧版「PNG 使用最佳无损压缩」勾选框，只在 v12→v13 迁移时读取，
	// 迁移后置空，新配置里不再写这个字段。
	LegacyPNGOptimize *bool `json:"pngOptimize,omitempty"`
}

func defaultImageCompressSettings() ImageCompressSettings {
	return ImageCompressSettings{
		Engine: "local", Enabled: true, Command: "tiny", JPEGQuality: 80, WebPQuality: 80, PNGLevel: 3, PNGLossy: true,
		CloudConcurrency: defaultCloudConcurrency, QuotaRefreshHours: defaultQuotaRefreshHours,
	}
}
