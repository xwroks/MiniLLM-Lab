package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestUIPagesUseSharedUIKit(t *testing.T) {
	for name, html := range map[string]string{"player": pageHTML, "admin": adminPageHTML} {
		if !strings.Contains(html, "{{UIKIT_CSS}}") {
			t.Fatalf("%s page does not include {{UIKIT_CSS}}", name)
		}
		if !strings.Contains(html, "{{UIKIT_JS}}") {
			t.Fatalf("%s page does not include {{UIKIT_JS}}", name)
		}
		if !strings.Contains(html, "<script>{{UIKIT_JS}}</script>") {
			t.Fatalf("%s page must wrap {{UIKIT_JS}} in a script tag", name)
		}
		rendered := renderPageTemplate(html)
		if strings.Contains(rendered, "{{UIKIT_CSS}}") || strings.Contains(rendered, "{{UIKIT_JS}}") || strings.Contains(rendered, "{{VERSION}}") {
			t.Fatalf("%s page template placeholders were not rendered", name)
		}
		if !strings.Contains(rendered, "AI股灵 UI Kit v1") {
			t.Fatalf("%s page does not render the shared UI kit", name)
		}
	}
	for _, required := range []string{
		"--ui-control-h:36px",
		"input[type=\"checkbox\"]",
		".btn.mini",
		".modal-actions button",
		".seg",
		"cursor:pointer",
		".field label",
		".ellipsis",
		"text-overflow:ellipsis",
	} {
		if !strings.Contains(uiKitCSS, required) {
			t.Fatalf("uiKitCSS missing %q", required)
		}
	}
	for _, required := range []string{
		"naturalWidths",
		"MutationObserver",
		"maxCol",
		"data-autofit",
		"text-overflow",
	} {
		if !strings.Contains(uiKitJS, required) {
			t.Fatalf("uiKitJS missing %q", required)
		}
	}
}

func TestUIPagesUseUnifiedControlClasses(t *testing.T) {
	inputRe := regexp.MustCompile(`(?i)<input\b[^>]*>`)
	selectRe := regexp.MustCompile(`(?i)<select\b[^>]*>`)
	textareaRe := regexp.MustCompile(`(?i)<textarea\b[^>]*>`)
	for name, html := range map[string]string{"player": pageHTML, "admin": adminPageHTML} {
		for _, tag := range inputRe.FindAllString(html, -1) {
			typ := ""
			if m := regexp.MustCompile(`(?i)type="([^"]*)"`).FindStringSubmatch(tag); len(m) == 2 {
				typ = strings.ToLower(m[1])
			}
			switch typ {
			case "checkbox":
				if !strings.Contains(tag, "ui-check") {
					t.Errorf("%s checkbox missing ui-check: %s", name, tag)
				}
			case "radio", "hidden", "range", "file", "color":
				continue
			default:
				if !regexp.MustCompile(`(?i)class="[^"]*\binput\b`).MatchString(tag) {
					t.Errorf("%s input missing .input: %s", name, tag)
				}
			}
		}
		for _, tag := range selectRe.FindAllString(html, -1) {
			if !regexp.MustCompile(`(?i)class="[^"]*\binput\b`).MatchString(tag) {
				t.Errorf("%s select missing .input: %s", name, tag)
			}
		}
		for _, tag := range textareaRe.FindAllString(html, -1) {
			if !regexp.MustCompile(`(?i)class="[^"]*\binput\b`).MatchString(tag) {
				t.Errorf("%s textarea missing .input: %s", name, tag)
			}
		}
	}
}

func TestUIPagesDoNotInlineControlSizing(t *testing.T) {
	buttonRe := regexp.MustCompile(`(?i)<button\b[^>]*>`)
	visual := regexp.MustCompile(`(?i)(padding|font-size|background|border|color|height|width|border-radius)\s*:`)
	for name, html := range map[string]string{"player": pageHTML, "admin": adminPageHTML} {
		for _, tag := range buttonRe.FindAllString(html, -1) {
			style := regexp.MustCompile(`(?i)style="([^"]*)"`).FindStringSubmatch(tag)
			if len(style) == 2 && visual.MatchString(style[1]) {
				t.Errorf("%s button has inline visual sizing; use .btn/.mini: %s", name, tag)
			}
		}
	}
}
