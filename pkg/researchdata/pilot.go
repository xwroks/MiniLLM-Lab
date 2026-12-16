package researchdata

import (
	"sort"
)

// PilotQuotas 给出 pilot 各板块目标数（默认 42：main 16 / gem 10 / star 8 / bse 8）。
// 采用最大余数法并保证各板块配额之和严格等于 size（小 size 时可为 0）。
func PilotQuotas(size int) map[string]int {
	if size <= 0 {
		size = 42
	}
	q := map[string]int{"main": 0, "gem": 0, "star": 0, "bse": 0}
	order := []string{"main", "gem", "star", "bse"}
	weights := map[string]float64{"main": 0.38, "gem": 0.24, "star": 0.19, "bse": 0.19}
	type rem struct {
		b    string
		frac float64
		idx  int
	}
	rems := make([]rem, 0, 4)
	used := 0
	for i, b := range order {
		v := float64(size) * weights[b]
		n := int(v)
		q[b] = n
		used += n
		rems = append(rems, rem{b: b, frac: v - float64(n), idx: i})
	}
	sort.SliceStable(rems, func(i, j int) bool {
		if rems[i].frac != rems[j].frac {
			return rems[i].frac > rems[j].frac
		}
		return rems[i].idx < rems[j].idx
	})
	for i := 0; used < size; i++ {
		q[rems[i%len(rems)].b]++
		used++
	}
	return q
}

// SelectPilot 从全市场证券中确定性地抽取 pilot 样本：
//  1. 先纳入核心池（存在于快照中者），按板块配额占用名额；
//  2. 再纳入最多 2 只 ST（覆盖 ST 名称/风险警示；实测主板 ST 同 10% 带、双创 20%），优先主板块；
//  3. 其余按板块配额从排序后的代码中均匀间隔抽取。
//
// 同一输入多次调用结果完全一致；输出按代码升序。
func SelectPilot(secs []Security, corePool []string, size int) []string {
	if size <= 0 {
		size = 42
	}
	if size > len(secs) {
		size = len(secs)
	}
	if size == 0 {
		return nil
	}
	byCode := make(map[string]Security, len(secs))
	groups := map[string][]string{}
	for _, s := range secs {
		byCode[s.Code] = s
		groups[s.Board] = append(groups[s.Board], s.Code)
	}
	boardOrder := []string{"main", "gem", "star", "bse"}
	for b := range groups {
		sort.Strings(groups[b])
	}
	quotas := PilotQuotas(size)
	// 配额不能超过该板块实际数量；多余名额按顺序让给其它板块。
	for _, b := range boardOrder {
		if quotas[b] > len(groups[b]) {
			quotas[b] = len(groups[b])
		}
	}
	used := 0
	for _, b := range boardOrder {
		used += quotas[b]
	}
	for used < size {
		progressed := false
		for _, b := range boardOrder {
			if used >= size {
				break
			}
			if quotas[b] < len(groups[b]) {
				quotas[b]++
				used++
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}

	selected := map[string]bool{}
	counts := map[string]int{}
	add := func(code string) bool {
		if selected[code] {
			return false
		}
		s, ok := byCode[code]
		if !ok || counts[s.Board] >= quotas[s.Board] {
			return false
		}
		selected[code] = true
		counts[s.Board]++
		return true
	}

	// 1) 核心池（保持输入顺序的确定性：排序后加入）。
	core := append([]string(nil), corePool...)
	sort.Strings(core)
	for _, c := range core {
		add(c)
	}
	// 2) ST 样本：最多 2 只，优先 main，其次 gem/star/bse。
	stPicked := 0
	for _, b := range boardOrder {
		if stPicked >= 2 {
			break
		}
		for _, c := range groups[b] {
			if stPicked >= 2 {
				break
			}
			if byCode[c].IsST && add(c) {
				stPicked++
			}
		}
	}
	// 3) 均匀间隔填充各板块。
	for _, b := range boardOrder {
		need := quotas[b] - counts[b]
		if need <= 0 {
			continue
		}
		candidates := make([]string, 0, len(groups[b]))
		for _, c := range groups[b] {
			if !selected[c] {
				candidates = append(candidates, c)
			}
		}
		for _, c := range evenPick(candidates, need) {
			add(c)
		}
	}
	// 4) 若仍有空位（例如某板块超配额），从全部未选代码均匀补齐。
	if len(selected) < size {
		all := make([]string, 0, len(secs))
		for _, c := range sortedCodeList(byCode) {
			if !selected[c] {
				all = append(all, c)
			}
		}
		need := size - len(selected)
		for _, c := range evenPick(all, need) {
			if len(selected) >= size {
				break
			}
			selected[c] = true
		}
	}
	out := make([]string, 0, len(selected))
	for c := range selected {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

func sortedCodeList(m map[string]Security) []string {
	out := make([]string, 0, len(m))
	for c := range m {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// evenPick 从升序 codes 中均匀取至多 n 个（确定性、不重复）。
func evenPick(codes []string, n int) []string {
	if n <= 0 || len(codes) == 0 {
		return nil
	}
	if n >= len(codes) {
		return append([]string(nil), codes...)
	}
	out := make([]string, 0, n)
	used := make(map[int]bool, n)
	for i := 0; i < n; i++ {
		idx := i * len(codes) / n
		for used[idx] {
			idx = (idx + 1) % len(codes)
		}
		used[idx] = true
		out = append(out, codes[idx])
	}
	return out
}
