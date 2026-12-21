package reasoning

import (
	"fmt"
	"strings"
)

// Option 描述某个模型支持的一档推理强度。
type Option struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	Recommended bool   `json:"recommended,omitempty"`
}

// Spec 描述一个模型家族支持的推理强度档位、协议参数与默认推荐档位。
type Spec struct {
	Key        string   `json:"key"`
	Label      string   `json:"label"`
	Param      string   `json:"param"`
	Default    string   `json:"default"`
	Options    []Option `json:"options"`
	Hint       string   `json:"hint"`
	MatchAll   []string `json:"match_all,omitempty"`
	MatchAny   []string `json:"match_any,omitempty"`
	ExcludeAny []string `json:"exclude_any,omitempty"`
}

var profileList = []Spec{
	{
		Key:      "minimax-m4",
		Label:    "MiniMax-M4",
		Param:    "output_config.effort",
		Default:  "max",
		MatchAll: []string{"minimax", "m4"},
		Options: []Option{
			{Value: "low", Label: "低（low）"},
			{Value: "medium", Label: "中（medium）"},
			{Value: "high", Label: "高（high）"},
			{Value: "xhigh", Label: "超高（xhigh）"},
			{Value: "max", Label: "最高（max）", Recommended: true},
		},
		Hint: "当前识别为 MiniMax-M4：使用 output_config.effort，支持 low / medium / high / xhigh / max，默认推荐最高档 max。",
	},
	{
		Key:        "claude",
		Label:      "Claude 扩展思考",
		Param:      "thinking.budget_tokens",
		Default:    "high",
		MatchAny:   []string{"claude"},
		ExcludeAny: []string{"claude-3-", "claude-2", "claude-instant", "claude-1"},
		Options: []Option{
			{Value: "low", Label: "低（low · 1024 tokens）"},
			{Value: "medium", Label: "中（medium · 4096 tokens）"},
			{Value: "high", Label: "高（high · 8192 tokens）", Recommended: true},
		},
		Hint: "当前识别为 Claude 扩展思考模型：使用 thinking.budget_tokens，支持 low / medium / high，默认推荐最高档 high（8192 tokens）。",
	},
	{
		Key:      "deepseek",
		Label:    "DeepSeek V4 / Flash",
		Param:    "reasoning_effort",
		Default:  "max",
		MatchAll: []string{"deepseek"},
		MatchAny: []string{"v4", "flash"},
		Options: []Option{
			{Value: "none", Label: "关闭（none）"},
			{Value: "low", Label: "低（low）"},
			{Value: "high", Label: "高（high）"},
			{Value: "max", Label: "最高（max）", Recommended: true},
		},
		Hint: "当前识别为 DeepSeek V4 / Flash：使用 reasoning_effort，支持 none / low / high / max，默认推荐最高档 max。",
	},
	{
		Key:      "glm5",
		Label:    "GLM-5 系",
		Param:    "reasoning_effort",
		Default:  "max",
		MatchAny: []string{"glm-5", "glm5"},
		Options: []Option{
			{Value: "low", Label: "低（low）"},
			{Value: "high", Label: "高（high）"},
			{Value: "max", Label: "最高（max）", Recommended: true},
		},
		Hint: "当前识别为 GLM-5 系：使用 reasoning_effort，支持 low / high / max，默认推荐最高档 max。",
	},
	{
		Key:      "openai-xhigh",
		Label:    "OpenAI GPT-5.2+ / codex-max",
		Param:    "reasoning_effort",
		Default:  "xhigh",
		MatchAny: []string{"gpt-5.2", "gpt-5.4", "gpt-5.5", "gpt-5.6", "gpt-6", "codex-max"},
		Options: []Option{
			{Value: "low", Label: "低（low）"},
			{Value: "medium", Label: "中（medium）"},
			{Value: "high", Label: "高（high）"},
			{Value: "xhigh", Label: "超高（xhigh）", Recommended: true},
		},
		Hint: "当前识别为 OpenAI GPT-5.2+ / codex-max：使用 reasoning_effort，支持 low / medium / high / xhigh，默认推荐最高档 xhigh。",
	},
	{
		Key:      "openai-high",
		Label:    "OpenAI GPT-5 / o 系",
		Param:    "reasoning_effort",
		Default:  "high",
		MatchAny: []string{"gpt-5", "o1", "o3", "o4"},
		Options: []Option{
			{Value: "low", Label: "低（low）"},
			{Value: "medium", Label: "中（medium）"},
			{Value: "high", Label: "高（high）", Recommended: true},
		},
		Hint: "当前识别为 OpenAI GPT-5 / o 系：使用 reasoning_effort，支持 low / medium / high，默认推荐最高档 high。",
	},
}

func unsupportedSpec() Spec {
	return Spec{
		Key:     "unsupported",
		Label:   "未识别模型",
		Options: []Option{},
		Hint:    "未识别到该模型支持推理强度参数，调用时保持不传，由大模型默认执行。",
	}
}

func matches(spec Spec, model string) bool {
	for _, token := range spec.MatchAll {
		if !strings.Contains(model, strings.ToLower(token)) {
			return false
		}
	}
	if len(spec.MatchAny) > 0 {
		hit := false
		for _, token := range spec.MatchAny {
			if strings.Contains(model, strings.ToLower(token)) {
				hit = true
				break
			}
		}
		if !hit {
			return false
		}
	}
	for _, token := range spec.ExcludeAny {
		if strings.Contains(model, strings.ToLower(token)) {
			return false
		}
	}
	return len(spec.MatchAll) > 0 || len(spec.MatchAny) > 0
}

func cloneSpec(spec Spec) Spec {
	out := spec
	out.Options = append([]Option(nil), spec.Options...)
	out.MatchAll = append([]string(nil), spec.MatchAll...)
	out.MatchAny = append([]string(nil), spec.MatchAny...)
	out.ExcludeAny = append([]string(nil), spec.ExcludeAny...)
	return out
}

// Profiles 返回供前后端共用的模型推理强度配置定义。
func Profiles() []Spec {
	out := make([]Spec, 0, len(profileList))
	for _, spec := range profileList {
		out = append(out, cloneSpec(spec))
	}
	return out
}

// SpecFor 按模型名称识别推理强度配置；provider 预留给不同协议扩展，当前以模型标识为准。
func SpecFor(provider, model string) Spec {
	_ = provider
	m := strings.ToLower(strings.TrimSpace(model))
	if m != "" {
		for _, spec := range profileList {
			if matches(spec, m) {
				return cloneSpec(spec)
			}
		}
	}
	return unsupportedSpec()
}

// HasOption 判断模型是否支持某个推理强度档位。
func HasOption(spec Spec, value string) bool {
	v := strings.ToLower(strings.TrimSpace(value))
	for _, opt := range spec.Options {
		if opt.Value == v {
			return true
		}
	}
	return false
}

// Validate 校验推理强度是否属于当前模型支持的档位；空串表示使用默认推荐档位。
func Validate(provider, model, effort string) error {
	v := strings.ToLower(strings.TrimSpace(effort))
	if v == "" {
		return nil
	}
	spec := SpecFor(provider, model)
	if len(spec.Options) == 0 {
		return fmt.Errorf("当前模型不支持配置推理强度")
	}
	if HasOption(spec, v) {
		return nil
	}
	values := make([]string, 0, len(spec.Options))
	for _, opt := range spec.Options {
		values = append(values, opt.Value)
	}
	return fmt.Errorf("当前模型推理强度仅支持：%s", strings.Join(values, " / "))
}

// LegacyEffortToActual 将旧版通用的 low/medium/high 选择按旧映射语义转换为模型实际档位。
// 仅用于一次性数据迁移；新保存的数据直接使用模型实际档位，不再走此函数。
func LegacyEffortToActual(provider, model, effort string) string {
	v := strings.ToLower(strings.TrimSpace(effort))
	if v == "" {
		return ""
	}
	spec := SpecFor(provider, model)
	if len(spec.Options) == 0 {
		return v
	}
	// 已经是旧版不存在的实际档位时直接保留。
	if v != "low" && v != "medium" && v != "high" {
		if HasOption(spec, v) {
			return v
		}
		return spec.Default
	}
	switch v {
	case "low":
		if HasOption(spec, "low") {
			return "low"
		}
	case "medium":
		if HasOption(spec, "medium") {
			return "medium"
		}
		// 旧版 DeepSeek / GLM 的 medium 映射为 high。
		if HasOption(spec, "high") {
			return "high"
		}
	case "high":
		// 旧版 high 在所有识别模型中均代表最高档。
		if spec.Default != "" {
			return spec.Default
		}
	}
	if HasOption(spec, v) {
		return v
	}
	return spec.Default
}
