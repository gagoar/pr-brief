package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// processFixturePath is absolute, taken before a test changes directory.
var processFixturePath, _ = filepath.Abs(filepath.Join("..", "..", "internal", "diagram", "testdata", "process.flow.json"))

func processFixture(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(processFixturePath)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "process.json")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

const processRows = "| Step | Before | After |\n|---|---|---|\n" +
	"| Invite link | The link was plain and never expired. | The code is one-time and expires. |\n\n"

// bigPictureDraft is a description as the skill writes it, before `assemble`: the placeholders,
// no fold. marker holds the parts, such as `process=on flows=folded`.
func bigPictureDraft(process, flow, marker string) string {
	d := fmt.Sprintf(descTemplate, "github-dark", "{{diagram "+flow+"}}\n")
	d = strings.Replace(d, "theme=github-dark -->", "theme=github-dark "+marker+" -->", 1)
	return strings.Replace(d, "## Change map\n", "## Change map\n### Before and after\n{{process "+process+"}}\n"+processRows, 1)
}

func assembleDraft(t *testing.T, d, draft string, extra ...string) (int, string, string) {
	t.Helper()
	bp := filepath.Join(d, "draft.md")
	if err := os.WriteFile(bp, []byte(draft), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	args := append([]string{"--body", bp, "--remote", "https://github.com/o/r", "--branch", "b", "--no-tickets"}, extra...)
	code := runAssemble(args, nil, &out, &errb)
	return code, out.String(), errb.String()
}

func TestAssembleDrawsTheProcessViewAndFoldsTheFlows(t *testing.T) {
	flow := fixtureFlow(t)
	d := isolate(t)
	code, out, errs := assembleDraft(t, d, bigPictureDraft(processFixture(t), flow, "process=on flows=folded"))
	if code != 0 {
		t.Fatalf("assemble: %s", errs)
	}
	if strings.Contains(out, "{{") {
		t.Errorf("a placeholder is left:\n%s", out)
	}
	for _, want := range []string{"### Before and after\n<!-- pr-brief:process ", "subgraph BEFORE", "<details>\n<summary>Flows (1): the changed code behind each step</summary>\n\n### Flow 1", "</details>\n\n## Review guide"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Index(out, "### Before and after") > strings.Index(out, "<details>") {
		t.Error("the process view must come before the fold")
	}
	if code, o := gateText(t, d, out); code != 0 {
		t.Errorf("an assembled big-picture description must pass the gate: %s", o)
	}
	// Assembling again changes nothing: the fold is not wrapped twice.
	code, again, _ := assembleDraft(t, d, strings.Replace(out, "<!-- pr-brief:tool v", "<!-- x v", 1))
	if code != 0 || strings.Count(again, "<details>") != strings.Count(out, "<details>") {
		t.Errorf("a second assemble wrapped the fold again")
	}
}

func TestAssembleLeavesFlowsVisibleWhenTheMarkerSaysSo(t *testing.T) {
	flow := fixtureFlow(t)
	d := isolate(t)
	code, out, errs := assembleDraft(t, d, bigPictureDraft(processFixture(t), flow, "process=on flows=visible"))
	if code != 0 {
		t.Fatalf("assemble: %s", errs)
	}
	if strings.Contains(out, "Flows (") {
		t.Errorf("flows=visible must not fold:\n%s", out)
	}
	if code, o := gateText(t, d, out); code != 0 {
		t.Errorf("on + visible must pass the gate: %s", o)
	}
}

func TestAssembleRefusesAPlainTextProcessViewAndABadFile(t *testing.T) {
	d := isolate(t)
	pf := processFixture(t)
	if code, out, _ := assembleDraft(t, d, "{{process "+pf+"}}\n", "--format", "ascii"); code != 1 || out != "" {
		t.Errorf("a plain-text view is drawn by hand: code %d, out %q", code, out)
	}
	if code, out, _ := assembleDraft(t, d, "{{process nope.json}}\n"); code != 1 || out != "" {
		t.Errorf("a missing file: code %d, out %q", code, out)
	}
}

func TestTheLayoutSettingDecidesWhatTheGateAllows(t *testing.T) {
	flow := fixtureFlow(t)
	d := isolate(t)
	set := func(args ...string) {
		t.Helper()
		var out, errb bytes.Buffer
		if code := runConfig(append([]string{"set"}, args...), &out, &errb); code != 0 {
			t.Fatalf("config set %v: %s", args, errb.String())
		}
	}
	_, bigPicture, errs := assembleDraft(t, d, bigPictureDraft(processFixture(t), flow, "process=on flows=folded"))
	if errs != "" && strings.Contains(errs, "error") {
		t.Fatal(errs)
	}
	_, classic, _ := assembleDraft(t, d, fmt.Sprintf(descTemplate, "github-dark", "{{diagram "+flow+"}}\n"))

	// No config: the marker decides, and both pass.
	for name, text := range map[string]string{"big-picture body": bigPicture, "classic body": classic} {
		if code, o := gateText(t, d, text); code != 0 {
			t.Errorf("%s with no config: %s", name, o)
		}
	}
	// code-first: only the classic body.
	set("diagram.layout", "code-first", "--scope", "repo")
	if code, _ := gateText(t, d, classic); code != 0 {
		t.Error("code-first must allow the classic body")
	}
	if code, o := gateText(t, d, bigPicture); code != 1 || !strings.Contains(o, "diagram.layout") {
		t.Errorf("code-first must refuse the big-picture body: %d %s", code, o)
	}
	// big-picture: its own body, and the classic body as the fallback.
	set("diagram.layout", "big-picture", "--scope", "repo")
	for name, text := range map[string]string{"big-picture body": bigPicture, "fallback body": classic} {
		if code, o := gateText(t, d, text); code != 0 {
			t.Errorf("%s under big-picture: %s", name, o)
		}
	}
	// custom on + visible: only that.
	set("diagram.layout", "custom", "--scope", "repo")
	set("diagram.parts.flows", "visible", "--scope", "repo")
	if code, o := gateText(t, d, bigPicture); code != 1 || !strings.Contains(o, "process=on flows=visible") {
		t.Errorf("custom on+visible must refuse a folded body: %d %s", code, o)
	}
}

func TestConfigShowAndGetListTheLayout(t *testing.T) {
	isolate(t)
	var out, errb bytes.Buffer
	if code := runConfig([]string{"show"}, &out, &errb); code != 0 {
		t.Fatal(errb.String())
	}
	for _, want := range []string{"diagram.layout   big-picture  (default)", "process view on, flows folded"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("config show lacks %q:\n%s", want, out.String())
		}
	}
	for key, want := range map[string]string{"diagram.layout": "big-picture", "diagram.parts.process": "on", "diagram.parts.flows": "folded"} {
		out.Reset()
		if code := runConfig([]string{"get", key}, &out, &errb); code != 0 || strings.TrimSpace(out.String()) != want {
			t.Errorf("config get %s = %q", key, out.String())
		}
	}
	out.Reset()
	if code := runConfig([]string{"show", "--json"}, &out, &errb); code != 0 || !strings.Contains(out.String(), `"diagram.layoutSource": "default"`) {
		t.Errorf("config show --json: %s", out.String())
	}
}

func TestDiagramProcessPlainTextPrintsTheCommentAndTheSpec(t *testing.T) {
	isolate(t)
	var out, errb bytes.Buffer
	if code := runDiagram([]string{"--process", processFixture(t), "--format", "ascii"}, nil, &out, &errb); code != 0 {
		t.Fatal(errb.String())
	}
	if !strings.HasPrefix(out.String(), "<!-- pr-brief:process ") || !strings.Contains(out.String(), "```text") {
		t.Errorf("stdout:\n%s", out.String())
	}
	if !strings.Contains(errb.String(), "Before. Boxes.") || !strings.Contains(errb.String(), "After. Boxes.") {
		t.Errorf("stderr lacks the spec:\n%s", errb.String())
	}
	if code := runDiagram([]string{"--process", processFixture(t), "--flow", "x.json"}, nil, &out, &errb); code != 2 {
		t.Errorf("--process with --flow must be refused, got %d", code)
	}
}

// A real pull request has the shape: a pr-brief block, then sections the
// author wrote by hand (the Before and after chart, Measurement, Permissions, Known limits).
// A rewrite must not erase them.
func TestImproveKeepsTheSectionsAfterTheEndMarker(t *testing.T) {
	d := isolate(t)
	cur := filepath.Join(d, "cur.md")
	man := filepath.Join(d, "managed.md")
	trailing := "## Measurement\n\n| Run | Found |\n|---|---|\n| Today | 5/115 |\n\n## Permissions\n\nNo job changes.\n\n## Known limits\n\n- The first review starts while CI runs.\n"
	os.WriteFile(cur, []byte("<!-- pr-brief:begin v1 style=ste -->\n## Brief\nold.\n<!-- pr-brief:end -->\n\n"+trailing), 0o644)
	os.WriteFile(man, []byte("<!-- pr-brief:begin v1 style=ste -->\n## Brief\nnew.\n<!-- pr-brief:end -->\n"), 0o644)

	args := []string{"improve", "--managed", man, "--current", cur, "--owner", "o", "--repo", "r", "--pr", "12", "--mode", "fold"}
	var out, errb bytes.Buffer
	if code := runBody(args, nil, &out, &errb); code != 0 {
		t.Fatalf("improve: %s", errb.String())
	}
	got := out.String()
	for _, want := range []string{"new.", "## Measurement", "5/115", "## Permissions", "## Known limits"} {
		if !strings.Contains(got, want) {
			t.Errorf("lost %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "old.") {
		t.Error("the old block must be replaced")
	}
	if strings.Index(got, "pr-brief:end") > strings.Index(got, "## Measurement") {
		t.Error("the kept text must come after the block")
	}

	// A second run changes nothing: the text is not kept twice.
	os.WriteFile(cur, []byte(got), 0o644)
	out.Reset()
	if code := runBody(args, nil, &out, &errb); code != 0 {
		t.Fatalf("second improve: %s", errb.String())
	}
	if out.String() != got || strings.Count(out.String(), "## Measurement") != 1 {
		t.Errorf("a second improve must be stable:\n%s", out.String())
	}

	// The earlier human text and the trailing text live together: both survive.
	os.WriteFile(cur, []byte("Hand written notes\n"), 0o644)
	out.Reset()
	runBody(args, nil, &out, &errb)
	withFold := out.String()
	os.WriteFile(cur, []byte(strings.Replace(withFold, "<details>", trailing+"\n<details>", 1)), 0o644)
	out.Reset()
	if code := runBody(args, nil, &out, &errb); code != 0 {
		t.Fatalf("improve with a fold: %s", errb.String())
	}
	if !strings.Contains(out.String(), "Hand written notes") || !strings.Contains(out.String(), "## Permissions") {
		t.Errorf("the fold and the trailing text must both stay:\n%s", out.String())
	}
}
