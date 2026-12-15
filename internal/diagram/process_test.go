package diagram

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gagoar/pr-brief/internal/theme"
)

var updateGolden = flag.Bool("update", false, "rewrite the process goldens")

func loadProcess(t *testing.T) Process {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "process.flow.json"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParseProcess(data)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestProcessRenderMatchesTheGoldens(t *testing.T) {
	for _, name := range []string{"github-light", "github-dark", "dracula", "alucard"} {
		t.Run(name, func(t *testing.T) {
			th, _ := theme.Get(name)
			got, err := RenderProcess(loadProcess(t), th)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("testdata", "golden", name+"-process.mmd")
			if *updateGolden {
				if err := os.WriteFile(path, []byte(got+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if got != strings.TrimRight(string(want), "\n") {
				t.Errorf("output differs from the golden\n--- got ---\n%s\n--- want ---\n%s", got, want)
			}
		})
	}
}

func TestProcessRendersTwoPanesAndLabelledEdges(t *testing.T) {
	th, _ := theme.Get("github-dark")
	got, _ := RenderProcess(loadProcess(t), th)
	for _, want := range []string{
		"graph LR",
		`subgraph BEFORE["Before"]`,
		`subgraph AFTER["After"]`,
		"direction TB",
		`B1(["Admin submits invite"]):::context`,
		`B2{"Email already known?"}:::context`,
		`B4["Build a plain invite link"]:::removed`,
		`A4["Make a one-time code"]:::added`,
		"B2 -->|yes| B3",
		"B4 -.-> B5", // a removed step: the call into or out of it is dotted
		"A4 ==> A5",  // an added step: new calls are thick
		"A5 --> A6",  // two modified steps: an existing call
		"BEFORE ~~~ AFTER",
		"class BEFORE,AFTER zone",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "IN,FN,OUT") {
		t.Error("a process view has no Input, Functions or Output zones")
	}
}

func TestProcessLinkStylesFollowTheEdgeOrder(t *testing.T) {
	th, _ := theme.Get("github-dark")
	got, _ := RenderProcess(loadProcess(t), th)
	// Before: B1>B2 existing(0), B2>B3 existing(1), B2>B4 removed(2), B4>B5 removed(3), B5>B6(4), B6>B7(5).
	// After: A1>A2(6), A2>A3(7), A2>A4 new(8), A4>A5 new(9), A5>A6(10), A6>A7 new(11), A6>A8 new(12).
	for _, want := range []string{"linkStyle 0,1,4,5,6,7,10 ", "linkStyle 8,9,11,12 ", "linkStyle 2,3 "} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestProcessCommentRoundTrips(t *testing.T) {
	p := loadProcess(t)
	line := ProcessComment(p)
	if !IsProcessComment(line) {
		t.Fatalf("not a process comment: %s", line)
	}
	if strings.Contains(strings.TrimSuffix(strings.TrimPrefix(line, "<!-- "), " -->"), "--") {
		t.Errorf("the comment holds `--`, which closes an HTML comment early: %s", line)
	}
	back, err := ParseProcessComment(line)
	if err != nil {
		t.Fatal(err)
	}
	th, _ := theme.Get("dracula")
	a, _ := RenderProcess(p, th)
	b, _ := RenderProcess(back, th)
	if a != b {
		t.Errorf("the comment lost something\n%s\n---\n%s", a, b)
	}
}

func TestProcessCommentKeepsAwkwardLabels(t *testing.T) {
	p := loadProcess(t)
	p.After.Nodes[3].Label = "Read a;b|c-d,e:f %"
	back, err := ParseProcessComment(ProcessComment(p))
	if err != nil {
		t.Fatal(err)
	}
	if got := back.After.Nodes[3].Label; got != "Read a;b|c-d,e:f %" {
		t.Errorf("label = %q", got)
	}
}

func TestProcessValidateRefusesWhatBreaksTheConvention(t *testing.T) {
	cases := map[string]func(p *Process){
		"label over 28 characters":      func(p *Process) { p.After.Nodes[3].Label = strings.Repeat("x", 29) },
		"a bracket in a label":          func(p *Process) { p.After.Nodes[3].Label = "Read (title)" },
		"markup in a label":             func(p *Process) { p.After.Nodes[3].Label = "Read <b>title</b>" },
		"an empty label":                func(p *Process) { p.After.Nodes[3].Label = " " },
		"a before id in the after pane": func(p *Process) { p.After.Nodes[3].ID = "B9" },
		"a duplicate id":                func(p *Process) { p.After.Nodes[3].ID = "A1" },
		"an added step in before":       func(p *Process) { p.Before.Nodes[0].Status = "added" },
		"a removed step in after":       func(p *Process) { p.After.Nodes[0].Status = "removed" },
		"an unknown kind":               func(p *Process) { p.After.Nodes[0].Kind = "loop" },
		"an edge to another pane":       func(p *Process) { p.After.Edges[0].To = "B2" },
		"an edge to nowhere":            func(p *Process) { p.After.Edges[0].To = "A99" },
		"a step that loops to itself":   func(p *Process) { p.After.Edges[0].To = "A1" },
		"too many steps in a pane": func(p *Process) {
			for i := 0; i < 5; i++ {
				p.After.Nodes = append(p.After.Nodes, PNode{ID: "A" + string(rune('1'+i)) + "0", Label: "x", Status: "added"})
			}
		},
		"too many edges in a pane": func(p *Process) {
			for i := 0; i < 15; i++ {
				p.After.Edges = append(p.After.Edges, PEdge{From: "A1", To: "A2"})
			}
		},
		"fewer than three steps after": func(p *Process) { p.After.Nodes, p.After.Edges = p.After.Nodes[:2], p.After.Edges[:1] },
		"nothing changed": func(p *Process) {
			for i := range p.Before.Nodes {
				p.Before.Nodes[i].Status = "context"
			}
			for i := range p.After.Nodes {
				p.After.Nodes[i].Status = "context"
			}
		},
		"a long edge label": func(p *Process) { p.After.Edges[1].Label = strings.Repeat("y", 13) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			p := loadProcess(t)
			mutate(&p)
			if err := p.Validate(); err == nil {
				t.Errorf("expected %s to be refused", name)
			}
		})
	}
}

func TestParseProcessRejectsUnknownKeys(t *testing.T) {
	for _, in := range []string{
		`{"before":{"nodes":[],"edges":[]},"after":{"nodes":[],"edges":[]},"extra":1}`,
		`{"version":2}`,
		`{} {}`,
	} {
		if _, err := ParseProcess([]byte(in)); err == nil {
			t.Errorf("expected an error for %s", in)
		}
	}
}

func TestProcessLegendNamesTheColoursInUse(t *testing.T) {
	got := ProcessLegend(loadProcess(t))
	for _, want := range []string{"added", "modified", "removed", "unchanged"} {
		if !strings.Contains(got, want) {
			t.Errorf("legend %q lacks %q", got, want)
		}
	}
}

func TestProcessPlainTextBoxesAreChecked(t *testing.T) {
	p := loadProcess(t)
	drawing := ""
	for _, c := range processBoxTexts(p) {
		drawing += "| " + c + " |\n"
	}
	if got := ProcessCellProblems(p, Cells(drawing)); len(got) != 0 {
		t.Errorf("a full drawing was refused: %v", got)
	}
	short := strings.Replace(drawing, "| + Make a one-time code |\n", "", 1)
	if got := ProcessCellProblems(p, Cells(short)); len(got) != 1 || !strings.Contains(got[0], "no box with the text `+ Make a one-time code`") {
		t.Errorf("a missing box = %v", got)
	}
	extra := drawing + "| Extra |\n"
	if got := ProcessCellProblems(p, Cells(extra)); len(got) != 1 || !strings.Contains(got[0], "not in the process") {
		t.Errorf("an extra box = %v", got)
	}
	// "Admin submits invite" sits in both panes: one drawn box is not enough.
	one := strings.Replace(drawing, "| . Admin submits invite |\n", "", 1)
	if got := ProcessCellProblems(p, Cells(one)); len(got) != 1 {
		t.Errorf("a box that both panes need, drawn once = %v", got)
	}
}

func TestProcessSpecListsEveryBoxAndCall(t *testing.T) {
	spec := ProcessSpec(loadProcess(t))
	for _, want := range []string{"Before. Boxes.", "After. Boxes.", "- Build a plain invite link", "+ Make a one-time code", "Email already known? -> Show an error", "answer `yes`"} {
		if !strings.Contains(spec, want) {
			t.Errorf("spec lacks %q", want)
		}
	}
}
