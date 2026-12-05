package source

import "testing"

func TestEastmoneySecid(t *testing.T) {
	cases := map[string]string{
		"sh600036": "1.600036",
		"sz000001": "0.000001",
		"sh000001": "1.000001",
		"sz399001": "0.399001",
		"600519":   "1.600519",
		"000858":   "0.000858",
	}
	for in, want := range cases {
		got, err := eastmoneySecid(in)
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if got != want {
			t.Fatalf("%s: got %s want %s", in, got, want)
		}
	}
	if _, err := eastmoneySecid("bad"); err == nil {
		t.Fatal("expected error for invalid code")
	}
}

func TestEastmoneyNumbers(t *testing.T) {
	if got := emFloat(float64(4205)); got != 4205 {
		t.Fatalf("float: %v", got)
	}
	if got := emFloat("42.05"); got != 42.05 {
		t.Fatalf("string: %v", got)
	}
	if got := emString(nil); got != "" {
		t.Fatalf("nil string: %q", got)
	}
	if got := emString("600036"); got != "600036" {
		t.Fatalf("string value: %q", got)
	}
}
