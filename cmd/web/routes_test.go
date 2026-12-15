package main

// 路由一致性回归测试。
//
// 背景：v7.6.x 曾出现 /api/moneyflow —— handlerFor 里有 case、handlers 文件里有
// 完整实现，但玩家端口白名单忘了登记，请求落到 /api/ 兜底返回 404。这类"漂移"
// 不会被编译期发现，也不会被业务测试覆盖，只能靠结构性断言拦住。
//
// 本测试读取 main.go 源码，双向校验：
//  1) handlerFor 的每个 case 必须至少被一个端口的白名单注册（否则永远 404）；
//  2) 白名单里的每个路径必须在 handlerFor 有 case（否则 routeAPI 拿到 nil handler）；
//  3) 同一路径不得在玩家/管理白名单内重复登记（重复会让 http.ServeMux panic）。

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

var (
	reRouteCase  = regexp.MustCompile(`case\s+"(/api/[^"]+)"\s*:`)
	reRouteBlock = regexp.MustCompile(`(?s)for _, p := range \[\]string\{(.*?)\n\t\} \{`)
	reRouteQuote = regexp.MustCompile(`"(/api/[^"]+)"`)
)

func loadRouteSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("读取 main.go 失败：%v", err)
	}
	return string(raw)
}

func TestAPIHandlerForCasesAreRegistered(t *testing.T) {
	src := loadRouteSource(t)

	cases := map[string]bool{}
	for _, m := range reRouteCase.FindAllStringSubmatch(src, -1) {
		cases[m[1]] = true
	}
	if len(cases) < 50 {
		t.Fatalf("只解析到 %d 条 handlerFor case，源码结构可能已变化", len(cases))
	}

	blocks := reRouteBlock.FindAllStringSubmatch(src, -1)
	if len(blocks) != 2 {
		t.Fatalf("预期解析到 2 个端口白名单块（玩家/管理），实际 %d 个", len(blocks))
	}
	registered := map[string]bool{}
	dup := map[string]int{}
	for _, b := range blocks {
		seen := map[string]bool{}
		for _, m := range reRouteQuote.FindAllStringSubmatch(b[1], -1) {
			if seen[m[1]] {
				t.Errorf("白名单内重复登记：%s", m[1])
			}
			seen[m[1]] = true
			registered[m[1]] = true
			dup[m[1]]++
		}
	}

	var orphan []string
	for p := range cases {
		if !registered[p] {
			orphan = append(orphan, p)
		}
	}
	if len(orphan) > 0 {
		t.Fatalf("以下接口在 handlerFor 有实现但未在任何端口注册，请求必然 404：\n  %s",
			strings.Join(sortedStrings(orphan), "\n  "))
	}

	var dangling []string
	for p := range registered {
		if !cases[p] {
			dangling = append(dangling, p)
		}
	}
	if len(dangling) > 0 {
		t.Fatalf("以下路径已注册但 handlerFor 无 case，routeAPI 会拿到 nil handler：\n  %s",
			strings.Join(sortedStrings(dangling), "\n  "))
	}
}

// 显式挂载（不走 routeAPI）的接口不应出现在 handlerFor 里，反之亦然。
// 这里只做一次"显式挂载名单"与"case 名单"的交集检查，避免同一路径两套实现。
func TestAPINoDoubleDispatch(t *testing.T) {
	src := loadRouteSource(t)

	cases := map[string]bool{}
	for _, m := range reRouteCase.FindAllStringSubmatch(src, -1) {
		cases[m[1]] = true
	}
	reExplicit := regexp.MustCompile(`(?:playerMux|adminMux)\.HandleFunc\("(/api/[^"]*)"`)
	var both []string
	for _, m := range reExplicit.FindAllStringSubmatch(src, -1) {
		if cases[m[1]] {
			both = append(both, m[1])
		}
	}
	if len(both) > 0 {
		t.Fatalf("以下路径既被显式挂载又出现在 handlerFor case 中，存在双分派风险：\n  %s",
			strings.Join(sortedStrings(both), "\n  "))
	}
}

// 参数版本接口已在 v7.14.0 并入配置版本并下线，不得重新出现在任何端口。
func TestRiskProfilesRemovedFromRoutes(t *testing.T) {
	src := loadRouteSource(t)
	if strings.Contains(src, `"/api/risk/profiles"`) {
		t.Fatal("/api/risk/profiles 已下线，不应再注册")
	}
	if strings.Contains(src, "handleRiskProfiles") {
		t.Fatal("handleRiskProfiles 已下线，不应再被分发")
	}
}

func sortedStrings(in []string) []string {
	out := append([]string(nil), in...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
