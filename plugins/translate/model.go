package main

type Provider struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Kind           string            `json:"kind"`
	Enabled        bool              `json:"enabled"`
	Configured     bool              `json:"configured"`
	Model          string            `json:"model"`
	BaseURL        string            `json:"baseUrl"`
	Description    string            `json:"description"`
	Credentials    map[string]string `json:"credentials"`
	UseSystemProxy bool              `json:"useSystemProxy"`
	// SupplierID 是 AI 翻译选择的 AI 供应商，地址和密钥在请求前从
	// AISuppliers 解析，不再冗余存在 Provider 里。
	SupplierID string `json:"supplierId"`
}

const defaultOpenAIBaseURL = "https://api.openai.com/v1"

var targetLangOptions = []struct {
	Label string
	Code  string
}{
	{"自动判断", "auto"},
	{"简体中文", "zh-CN"},
	{"繁体中文", "zh-TW"},
	{"英语", "en"},
	{"日语", "ja"},
	{"韩语", "ko"},
}

func langLabel(code string) string {
	for _, o := range targetLangOptions {
		if o.Code == code {
			return o.Label
		}
	}
	return targetLangOptions[0].Label
}

func langCode(label string) string {
	for _, o := range targetLangOptions {
		if o.Label == label {
			return o.Code
		}
	}
	return "auto"
}
