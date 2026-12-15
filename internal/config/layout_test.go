package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLayoutDefaultsToBigPicture(t *testing.T) {
	r, err := Resolve(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r.Layout != "big-picture" || r.LayoutSource != SourceDefault || r.Process != "on" || r.Flows != "folded" {
		t.Errorf("default layout = %s (%s), process %s, flows %s", r.Layout, r.LayoutSource, r.Process, r.Flows)
	}
}

func TestLayoutPresetsMeanTwoParts(t *testing.T) {
	d := t.TempDir()
	for layout, want := range map[string][2]string{
		"big-picture": {"on", "folded"},
		"code-first":  {"off", "visible"},
	} {
		p := writeFile(t, d, layout+".json", `{"version":1,"diagram":{"layout":"`+layout+`"}}`)
		r, err := Resolve(Options{RepoPath: p})
		if err != nil {
			t.Fatal(err)
		}
		if r.Process != want[0] || r.Flows != want[1] || r.LayoutSource != SourceRepo {
			t.Errorf("%s: process %s, flows %s, from %s", layout, r.Process, r.Flows, r.LayoutSource)
		}
	}
}

func TestCustomLayoutReadsEachPartAndStartsFromBigPicture(t *testing.T) {
	d := t.TempDir()
	cases := []struct {
		body           string
		process, flows string
	}{
		{`{"version":1,"diagram":{"layout":"custom"}}`, "on", "folded"},
		{`{"version":1,"diagram":{"layout":"custom","parts":{"flows":"visible"}}}`, "on", "visible"},
		{`{"version":1,"diagram":{"layout":"custom","parts":{"process":"off"}}}`, "off", "folded"},
		{`{"version":1,"diagram":{"layout":"custom","parts":{"flows":"off"}}}`, "on", "off"},
		{`{"version":1,"diagram":{"layout":"custom","parts":{"process":"off","flows":"visible"}}}`, "off", "visible"},
	}
	for i, c := range cases {
		p := writeFile(t, d, "c"+string(rune('a'+i))+".json", c.body)
		r, err := Resolve(Options{RepoPath: p})
		if err != nil {
			t.Fatalf("%s: %v", c.body, err)
		}
		if r.Process != c.process || r.Flows != c.flows {
			t.Errorf("%s: process %s, flows %s", c.body, r.Process, r.Flows)
		}
	}
}

func TestCustomLayoutRefusesNothingToDraw(t *testing.T) {
	_, err := Parse([]byte(`{"version":1,"diagram":{"layout":"custom","parts":{"process":"off","flows":"off"}}}`))
	if err == nil || !strings.Contains(err.Error(), "nothing to draw") {
		t.Errorf("want a nothing-to-draw error, got %v", err)
	}
}

func TestPartsNeedTheCustomLayout(t *testing.T) {
	for _, body := range []string{
		`{"version":1,"diagram":{"parts":{"flows":"visible"}}}`,
		`{"version":1,"diagram":{"layout":"big-picture","parts":{"flows":"visible"}}}`,
		`{"version":1,"diagram":{"layout":"custom","parts":{"flows":"hidden"}}}`,
		`{"version":1,"diagram":{"layout":"custom","parts":{"process":"maybe"}}}`,
		`{"version":1,"diagram":{"layout":"loud"}}`,
	} {
		if _, err := Parse([]byte(body)); err == nil {
			t.Errorf("expected error for %s", body)
		}
	}
}

func TestALayoutResetsThePartsOfAnEarlierLayer(t *testing.T) {
	d := t.TempDir()
	user := writeFile(t, d, "user.json", `{"version":1,"diagram":{"layout":"custom","parts":{"process":"off","flows":"visible"}}}`)
	repo := writeFile(t, d, "repo.json", `{"version":1,"diagram":{"layout":"custom"}}`)
	r, err := Resolve(Options{RepoPath: repo, UserPath: user})
	if err != nil {
		t.Fatal(err)
	}
	if r.Process != "on" || r.Flows != "folded" || r.LayoutSource != SourceRepo {
		t.Errorf("repo custom must not inherit the user's parts: process %s, flows %s", r.Process, r.Flows)
	}
}

func TestSetLayoutAndParts(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".pr-brief.json")
	if err := Set(p, "diagram.parts.flows", "visible"); err == nil || !strings.Contains(err.Error(), "diagram.layout custom first") {
		t.Fatalf("a part before custom must say so, got %v", err)
	}
	if err := Set(p, "diagram.layout", "custom"); err != nil {
		t.Fatal(err)
	}
	if err := Set(p, "diagram.parts.process", "off"); err != nil {
		t.Fatal(err)
	}
	if err := Set(p, "diagram.parts.flows", "visible"); err != nil {
		t.Fatal(err)
	}
	r, _ := Resolve(Options{RepoPath: p})
	if r.Process != "off" || r.Flows != "visible" {
		t.Fatalf("process %s, flows %s", r.Process, r.Flows)
	}
	if err := Set(p, "diagram.parts.flows", "off"); err == nil {
		t.Error("process off and flows off must be refused")
	}
	if err := Set(p, "diagram.layout", "code-first"); err != nil {
		t.Fatal(err)
	}
	r, _ = Resolve(Options{RepoPath: p})
	if r.Layout != "code-first" || r.Process != "off" || r.Flows != "visible" {
		t.Errorf("a preset drops the parts: %s, process %s, flows %s", r.Layout, r.Process, r.Flows)
	}
	for key, want := range map[string]string{"diagram.layout": "code-first", "diagram.parts.process": "off", "diagram.parts.flows": "visible"} {
		if got, err := r.Get(key); err != nil || got != want {
			t.Errorf("Get(%s) = %q, %v", key, got, err)
		}
	}
}
