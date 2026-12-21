package reasoning

import (
	"strings"
	"testing"
)

func optionValues(spec Spec) string {
	vals := make([]string, 0, len(spec.Options))
	for _, opt := range spec.Options {
		vals = append(vals, opt.Value)
	}
	return strings.Join(vals, ",")
}

func TestSpecForModelFamilies(t *testing.T) {
	cases := []struct {
		provider, model string
		key, def, vals  string
	}{
		{"anthropic", "MiniMax-M4", "minimax-m4", "max", "low,medium,high,xhigh,max"},
		{"anthropic", "claude-sonnet-4-5", "claude", "high", "low,medium,high"},
		{"openai-compat", "deepseek-v4-pro", "deepseek", "max", "none,low,high,max"},
		{"openai-compat", "deepseek-flash", "deepseek", "max", "none,low,high,max"},
		{"openai-compat", "glm-5.3-flash", "glm5", "max", "low,high,max"},
		{"openai-compat", "gpt-5.2", "openai-xhigh", "xhigh", "low,medium,high,xhigh"},
		{"openai-compat", "gpt-5.1-codex-max", "openai-xhigh", "xhigh", "low,medium,high,xhigh"},
		{"openai-compat", "gpt-5", "openai-high", "high", "low,medium,high"},
		{"openai-compat", "o3-mini", "openai-high", "high", "low,medium,high"},
		{"openai-compat", "gpt-4o", "unsupported", "", ""},
	}
	for _, tc := range cases {
		spec := SpecFor(tc.provider, tc.model)
		if spec.Key != tc.key || spec.Default != tc.def || optionValues(spec) != tc.vals {
			t.Fatalf("%s: got key=%s default=%s options=%s; want key=%s default=%s options=%s",
				tc.model, spec.Key, spec.Default, optionValues(spec), tc.key, tc.def, tc.vals)
		}
	}
}

func TestValidateReasoningEffortPerModel(t *testing.T) {
	valid := []struct{ model, effort string }{
		{"MiniMax-M4", ""}, {"MiniMax-M4", "xhigh"}, {"MiniMax-M4", "max"},
		{"deepseek-v4-pro", "none"}, {"deepseek-v4-pro", "max"},
		{"glm-5.3-flash", "high"}, {"glm-5.3-flash", "max"},
		{"gpt-5.2", "xhigh"}, {"gpt-5", "high"},
		{"claude-sonnet-4-5", "medium"},
		{"gpt-4o", ""},
	}
	for _, tc := range valid {
		if err := Validate("openai-compat", tc.model, tc.effort); err != nil {
			t.Fatalf("应允许 %s/%q: %v", tc.model, tc.effort, err)
		}
	}
	invalid := []struct{ model, effort string }{
		{"deepseek-v4-pro", "medium"},
		{"glm-5.3-flash", "medium"},
		{"gpt-5.2", "max"},
		{"claude-sonnet-4-5", "xhigh"},
		{"gpt-4o", "high"},
	}
	for _, tc := range invalid {
		if err := Validate("openai-compat", tc.model, tc.effort); err == nil {
			t.Fatalf("应拒绝 %s/%q", tc.model, tc.effort)
		}
	}
}

func TestLegacyEffortToActual(t *testing.T) {
	cases := []struct{ model, old, want string }{
		{"MiniMax-M4", "high", "max"},
		{"MiniMax-M4", "medium", "medium"},
		{"MiniMax-M4", "max", "max"},
		{"deepseek-v4-pro", "high", "max"},
		{"deepseek-v4-pro", "medium", "high"},
		{"glm-5.3-flash", "high", "max"},
		{"glm-5.3-flash", "medium", "high"},
		{"gpt-5.2", "high", "xhigh"},
		{"gpt-5.2", "medium", "medium"},
		{"gpt-5", "high", "high"},
		{"claude-sonnet-4-5", "high", "high"},
	}
	for _, tc := range cases {
		if got := LegacyEffortToActual("", tc.model, tc.old); got != tc.want {
			t.Fatalf("%s old=%s got=%s want=%s", tc.model, tc.old, got, tc.want)
		}
	}
}
