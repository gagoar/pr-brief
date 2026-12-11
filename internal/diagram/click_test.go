package diagram

import (
	"strings"
	"testing"

	"github.com/gagoar/pr-brief/internal/theme"
)

func TestTargetPicksTheLineAReaderCanReach(t *testing.T) {
	cases := []struct {
		name   string
		n      Node
		file   string
		line   int
		inDiff bool
		ok     bool
	}{
		{"modified opens a line the diff shows", Node{Status: "modified", File: "a.go", Line: 10, DiffLine: 90}, "a.go", 90, true, true},
		{"added with no diff line falls back to the start", Node{Status: "added", File: "a.go", Line: 10}, "a.go", 10, true, true},
		{"context opens the definition on the branch", Node{Status: "context", File: "a.go", Line: 10, DiffLine: 90}, "a.go", 10, false, true},
		{"removed has nowhere to go", Node{Status: "removed", File: "a.go", Line: 10}, "", 0, false, false},
		{"no file, no link", Node{Status: "added", Line: 10}, "", 0, false, false},
		{"no line, no link", Node{Status: "context", File: "a.go"}, "", 0, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			file, line, inDiff, ok := c.n.Target()
			if file != c.file || line != c.line || inDiff != c.inDiff || ok != c.ok {
				t.Errorf("Target() = %q, %d, %v, %v", file, line, inDiff, ok)
			}
		})
	}
}

func TestRenderLinkedAddsOneClickLinePerLinkedBox(t *testing.T) {
	f := load(t, "doc.flow.json")
	f.Nodes[0].File, f.Nodes[0].Line = "src/Invite/InviteCommand.cs", 18
	f.Nodes[1].File, f.Nodes[1].Line, f.Nodes[1].DiffLine = "src/Invite/CodeGenerator.cs", 42, 50
	th := theme.Default()
	plain, err := Render(f, th)
	if err != nil {
		t.Fatal(err)
	}
	got, err := RenderLinked(f, th, func(file string, line int, inDiff bool) string {
		return "https://example.test/" + file
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, plain) {
		t.Errorf("links changed the chart; they may only add lines at the end")
	}
	extra := strings.Split(strings.TrimPrefix(got, plain), "\n")[1:]
	want := []string{
		`  click F1 href "https://example.test/src/Invite/InviteCommand.cs" "src/Invite/InviteCommand.cs:18"`,
		`  click F2 href "https://example.test/src/Invite/CodeGenerator.cs" "src/Invite/CodeGenerator.cs:50"`,
	}
	if strings.Join(extra, "|") != strings.Join(want, "|") {
		t.Errorf("click lines = %q, want %q", extra, want)
	}
	// A link func that returns nothing, and no link func, change nothing.
	if s, _ := RenderLinked(f, th, func(string, int, bool) string { return "" }); s != plain {
		t.Error("an empty link changed the chart")
	}
	if s, _ := RenderLinked(f, th, nil); s != plain {
		t.Error("a nil link changed the chart")
	}
}

func TestNodeLocationIsChecked(t *testing.T) {
	base := load(t, "doc.flow.json")
	for name, mutate := range map[string]func(*Node){
		"line with no file": func(n *Node) { n.File, n.Line = "", 3 },
		"absolute path":     func(n *Node) { n.File, n.Line = "/etc/passwd", 3 },
		"parent path":       func(n *Node) { n.File, n.Line = "../x.go", 3 },
		"quote in path":     func(n *Node) { n.File, n.Line = `a"b.go`, 3 },
		"space in path":     func(n *Node) { n.File, n.Line = "a b.go", 3 },
		"negative line":     func(n *Node) { n.File, n.Line = "a.go", -1 },
	} {
		t.Run(name, func(t *testing.T) {
			f := base
			f.Nodes = append([]Node(nil), base.Nodes...)
			mutate(&f.Nodes[0])
			if err := f.Validate(); err == nil {
				t.Error("Validate accepted it")
			}
		})
	}
}

func TestFromReportCarriesTheLocation(t *testing.T) {
	report := `{"refs":{"I1":{"kind":"route"},"O1":{"kind":"db"}},"flows":[{"inputs":["I1"],"outputs":["O1"],
	"functions":[{"node":"F1","label":"A.Run","status":"modified","file":"src/a.go","line":10,"diffLine":14}],
	"edges":[{"from":"I1","to":"F1","status":"new"},{"from":"F1","to":"O1","status":"new"}]}]}`
	f, err := FromReport([]byte(report), 1)
	if err != nil {
		t.Fatal(err)
	}
	if n := f.Nodes[0]; n.File != "src/a.go" || n.Line != 10 || n.DiffLine != 14 {
		t.Errorf("node = %+v", n)
	}
}
