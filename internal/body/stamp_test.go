package body

import (
	"strings"
	"testing"
)

const stampBody = "intro\n<!-- pr-brief:begin v1 style=ste theme=github-dark -->\n## Brief\nText.\n<!-- pr-brief:end -->\nafter\n"

func TestStampIsTheLastLineOfTheBlockAndReadsBack(t *testing.T) {
	got := Stamp(stampBody, "0.9.0")
	if !strings.Contains(got, "Text.\n<!-- pr-brief:tool v0.9.0 -->\n<!-- pr-brief:end -->\nafter") {
		t.Fatalf("stamp is not just before the end marker:\n%s", got)
	}
	if v := ToolVersion(got); v != "0.9.0" {
		t.Errorf("ToolVersion = %q", v)
	}
	if ToolVersion(stampBody) != "" {
		t.Error("an unstamped body has a version")
	}
}

func TestStampReplacesAndNeverStacks(t *testing.T) {
	got := Stamp(Stamp(stampBody, "0.8.0"), "0.9.0")
	if strings.Count(got, "pr-brief:tool") != 1 || ToolVersion(got) != "0.9.0" {
		t.Errorf("stamps stacked or kept the old one:\n%s", got)
	}
	if Stamp(got, "0.9.0") != got {
		t.Error("stamping twice changed the body")
	}
}

func TestStampLeavesAlone(t *testing.T) {
	for name, c := range map[string][2]string{
		"dev build":   {stampBody, "0.1.0-dev"},
		"empty":       {stampBody, ""},
		"no block":    {"just text", "0.9.0"},
		"broken pair": {"<!-- pr-brief:begin v1 style=ste -->\ntext", "0.9.0"},
	} {
		if got := Stamp(c[0], c[1]); got != c[0] {
			t.Errorf("%s: body changed:\n%s", name, got)
		}
	}
}
