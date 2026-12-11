package gate

import (
	"strings"
	"testing"

	"github.com/gagoar/pr-brief/internal/body"
)

// broken has a finding the author did not cause: a rule that only a newer pr-brief knows.
func broken() string { return mutate("graph LR\n", "flowchart LR\n") }

func TestAGateOlderThanTheStampWarnsInsteadOfFailing(t *testing.T) {
	text := body.Stamp(broken(), "0.9.0")
	r := Check(text, Options{Version: "0.8.1"})
	if !r.OK() {
		t.Fatalf("an older gate failed a newer description: %+v", r.Findings)
	}
	if !strings.Contains(strings.Join(r.Warnings, "\n"), "written by pr-brief 0.9.0") {
		t.Errorf("no warning says why: %v", r.Warnings)
	}
}

func TestTheGateKeepsEveryFindingWhenItCanBeTrusted(t *testing.T) {
	cases := map[string]Options{
		"same version": {Version: "0.9.0"},
		"newer gate":   {Version: "0.10.0"},
		"dev gate":     {Version: "0.1.0-dev"},
		"unknown gate": {},
	}
	for name, o := range cases {
		t.Run(name, func(t *testing.T) {
			if Check(body.Stamp(broken(), "0.9.0"), o).OK() {
				t.Error("the gate let a finding through")
			}
		})
	}
	if Check(broken(), Options{Version: "0.8.1"}).OK() {
		t.Error("an unstamped description was let through")
	}
}

func TestTheLengthLimitIsNeverDowngraded(t *testing.T) {
	long := body.Stamp(good, "0.9.0") + strings.Repeat("x", 70000)
	if Check(long, Options{Version: "0.8.1"}).OK() {
		t.Error("a description over the host limit passed")
	}
}

func TestAStampedGoodBodyPasses(t *testing.T) {
	if r := Check(body.Stamp(good, "0.8.1"), Options{Version: "0.8.1"}); !r.OK() || strings.Contains(strings.Join(r.Warnings, "\n"), "written by") {
		t.Errorf("findings %+v warnings %v", r.Findings, r.Warnings)
	}
}

func TestVersionLess(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.8.1", "0.9.0", true}, {"0.8.1", "0.8.2", true}, {"0.8.1", "1.0.0", true}, {"0.9.0", "0.9.0", false},
		{"0.10.0", "0.9.0", false}, {"", "0.9.0", false}, {"0.1.0-dev", "0.9.0", false}, {"v0.8.0", "0.9.0", true}} {
		if got := versionLess(c.a, c.b); got != c.want {
			t.Errorf("versionLess(%q, %q) = %v", c.a, c.b, got)
		}
	}
}
