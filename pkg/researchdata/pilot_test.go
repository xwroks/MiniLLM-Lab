package researchdata

import (
	"reflect"
	"testing"
)

func TestClassifyCode(t *testing.T) {
	cases := []struct {
		in    string
		ok    bool
		board string
		limit float64
	}{
		{"sh600519", true, "main", 0.10},
		{"sh688001", true, "star", 0.20},
		{"sz000001", true, "main", 0.10},
		{"sz300750", true, "gem", 0.20},
		{"sz302132", true, "gem", 0.20}, // 中航成飞（创业板 302 段）
		{"bj920002", true, "bse", 0.30},
		{"sh000300", false, "", 0},
		{"sz399001", false, "", 0},
		{"bj899050", false, "", 0},
		{"sh510300", false, "", 0}, // ETF 不进股票池
		{"", false, "", 0},
		{"sh60051", false, "", 0},
	}
	for _, c := range cases {
		_, _, _, board, limit, ok := ClassifyCode(c.in)
		if ok != c.ok {
			t.Errorf("ClassifyCode(%q) ok=%v want %v", c.in, ok, c.ok)
			continue
		}
		if ok && (board != c.board || limit != c.limit) {
			t.Errorf("ClassifyCode(%q) board=%s limit=%v; want %s %v", c.in, board, limit, c.board, c.limit)
		}
	}
}

func TestSecurityLimitPct(t *testing.T) {
	cases := []struct {
		board string
		st    bool
		want  float64
	}{
		// 实测口径（task-22 修正）：主板 ST/*ST 同 10% 带（原 5% 规则与数据冲突）；双创 20% 含 ST；北交所 30%。
		{"main", false, 0.10}, {"main", true, 0.10},
		{"gem", false, 0.20}, {"gem", true, 0.20},
		{"star", false, 0.20}, {"star", true, 0.20},
		{"bse", false, 0.30}, {"bse", true, 0.30},
	}
	for _, c := range cases {
		if got := SecurityLimitPct(c.board, c.st); got != c.want {
			t.Errorf("SecurityLimitPct(%s,%v)=%v want %v", c.board, c.st, got, c.want)
		}
	}
}

func TestIsSTName(t *testing.T) {
	st := []string{"ST人福", "*ST九鼎", "S*ST前锋", "SST华新", "退市海润"}
	not := []string{"贵州茅台", "中航成飞", "N邦泽", "C某某"}
	for _, n := range st {
		if !IsSTName(n) {
			t.Errorf("IsSTName(%q)=false want true", n)
		}
	}
	for _, n := range not {
		if IsSTName(n) {
			t.Errorf("IsSTName(%q)=true want false", n)
		}
	}
}

func syntheticSecurities() []Security {
	var out []Security
	add := func(code, board string, isST bool) {
		_, _, ex, _, _, _ := ClassifyCode(code)
		out = append(out, Security{Code: code, Code6: code[2:], Exchange: ex, Board: board, Name: code, IsST: isST, LimitPct: SecurityLimitPct(board, isST)})
	}
	for i := 0; i < 45; i++ {
		add("sh60"+pad4(i), "main", false) // sh600000..sh600044
	}
	add("sh600053", "main", true)
	add("sh600079", "main", true)
	add("sh600519", "main", false)
	add("sz000001", "main", false)
	add("sz000333", "main", false)
	for i := 0; i < 40; i++ {
		add("sz301"+pad4(i), "gem", false) // sz301000..sz301039
	}
	add("sz300750", "gem", false)
	add("sz300027", "gem", true)
	for i := 0; i < 20; i++ {
		add("sh68"+pad4(i), "star", false)
	}
	for i := 0; i < 30; i++ {
		add("bj92"+pad4(i), "bse", false)
	}
	return out
}

func pad4(i int) string {
	s := "0000"
	d := []byte(s)
	for p := 3; p >= 0 && i > 0; p-- {
		d[p] = byte('0' + i%10)
		i /= 10
	}
	return string(d)
}

func TestSelectPilotDeterministicAndStratified(t *testing.T) {
	secs := syntheticSecurities()
	core := []string{"sh600519", "sz000333", "sz300750", "bj920001"} // 2 main + 1 gem + 1 bse
	a := SelectPilot(secs, core, 42)
	b := SelectPilot(secs, core, 42)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("not deterministic:\n%v\n%v", a, b)
	}
	if len(a) != 42 {
		t.Fatalf("len=%d want 42", len(a))
	}
	// 升序。
	for i := 1; i < len(a); i++ {
		if a[i-1] >= a[i] {
			t.Fatalf("not sorted at %d: %s >= %s", i, a[i-1], a[i])
		}
	}
	byCode := map[string]Security{}
	for _, s := range secs {
		byCode[s.Code] = s
	}
	// 核心池全部纳入。
	for _, c := range core {
		found := false
		for _, x := range a {
			if x == c {
				found = true
			}
		}
		if !found {
			t.Errorf("core %s missing from pilot", c)
		}
	}
	counts := map[string]int{}
	st := 0
	for _, c := range a {
		s, ok := byCode[c]
		if !ok {
			t.Fatalf("unknown code selected: %s", c)
		}
		counts[s.Board]++
		if s.IsST {
			st++
		}
	}
	if counts["bse"] == 0 || counts["star"] == 0 || counts["gem"] == 0 || counts["main"] == 0 {
		t.Errorf("boards not represented: %v", counts)
	}
	if st < 1 {
		t.Errorf("expected ST sample in pilot, got %d (%v)", st, counts)
	}
	want := PilotQuotas(42)
	for b, q := range want {
		if counts[b] != q {
			t.Errorf("board %s count=%d want %d (quotas=%v)", b, counts[b], q, want)
		}
	}
}

func TestSelectPilotSmall(t *testing.T) {
	secs := syntheticSecurities()
	for _, n := range []int{1, 5, 8, 20, 50, 500} {
		got := SelectPilot(secs, []string{"sh600519"}, n)
		want := n
		if want > len(secs) {
			want = len(secs)
		}
		if len(got) != want {
			t.Errorf("size %d: got %d want %d", n, len(got), want)
		}
	}
}

func TestEvenPick(t *testing.T) {
	codes := []string{"a", "b", "c", "d", "e", "f", "g"}
	got := evenPick(codes, 3)
	if len(got) != 3 {
		t.Fatalf("len=%d", len(got))
	}
	seen := map[string]bool{}
	for _, g := range got {
		if seen[g] {
			t.Fatalf("dup %s", g)
		}
		seen[g] = true
	}
	got = evenPick(codes, 10)
	if len(got) != len(codes) {
		t.Fatalf("n>len: %d", len(got))
	}
	if evenPick(nil, 3) != nil {
		t.Fatal("nil input should return nil")
	}
}
