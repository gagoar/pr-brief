package gate

import (
	"strings"
	"testing"

	dg "github.com/gagoar/pr-brief/internal/diagram"
	"github.com/gagoar/pr-brief/internal/host"
	"github.com/gagoar/pr-brief/internal/links"
	"github.com/gagoar/pr-brief/internal/theme"
)

var clickRepo = links.Repo{Host: host.GitHub, Owner: "o", Name: "r"}

// linkedFlow is testFlow with a place for each box to go: an added function and a modified one
// in the PR diff, and an unchanged one on the branch.
func linkedFlow() dg.Flow {
	f := testFlow
	f.Nodes = append([]dg.Node(nil), testFlow.Nodes...)
	f.Nodes[0].File, f.Nodes[0].Line, f.Nodes[0].DiffLine = "src/Invite/InviteCommand.cs", 18, 20
	f.Nodes[1].File, f.Nodes[1].Line, f.Nodes[1].DiffLine = "src/Invite/CodeGenerator.cs", 42, 50
	f.Nodes[2].File, f.Nodes[2].Line = "src/Users/UserQuery.cs", 9
	return f
}

func clickLink(file string, line int, inDiff bool) string {
	if inDiff {
		return clickRepo.DiffURLAt(7, file, line)
	}
	return clickRepo.BranchURLAt("feat/x", file, line)
}

func linkedBody(t *testing.T) string {
	t.Helper()
	src, err := dg.RenderLinked(linkedFlow(), theme.Default(), clickLink)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(goodTemplate, "@@DIAGRAM@@", src, 1)
	s = strings.Replace(s, "@@READFIRST@@", readRow, 1)
	return strings.Replace(s, "@@LEGEND@@", dg.FlowLegend(testFlow), 1)
}

func TestLinkedBoxesPass(t *testing.T) {
	body := linkedBody(t)
	if !strings.Contains(body, `click F2 href "https://github.com/o/r/pull/7/files#diff-`) {
		t.Fatalf("the body has no link on F2:\n%s", body)
	}
	if !strings.Contains(body, `click F3 href "https://github.com/o/r/blob/feat/x/src/Users/UserQuery.cs#L9" "src/Users/UserQuery.cs:9"`) {
		t.Fatalf("the unchanged function does not open on the branch:\n%s", body)
	}
	if r := Check(body, Options{}); !r.OK() {
		t.Fatalf("a body with the tool's links failed: %+v", r.Findings)
	}
}

func TestLinkedBoxesAreChecked(t *testing.T) {
	body := linkedBody(t)
	f2 := clickRepo.DiffURLAt(7, "src/Invite/CodeGenerator.cs", 50)
	cases := []struct{ name, old, new, want string }{
		{"line differs from the tooltip", f2 + `" "src/Invite/CodeGenerator.cs:50`, clickRepo.DiffURLAt(7, "src/Invite/CodeGenerator.cs", 51) + `" "src/Invite/CodeGenerator.cs:50`, "does not lead to line 50"},
		{"another file's anchor", f2 + `" "src/Invite/CodeGenerator.cs:50`, f2 + `" "src/Other.cs:50`, "does not lead to line 50 of src/Other.cs"},
		{"pinned to a commit", "blob/feat/x/src/Users/UserQuery.cs#L9", "blob/0123456789abcdef0123456789abcdef01234567/src/Users/UserQuery.cs#L9", "pinned to a commit"},
		{"not https", f2, "javascript:alert(1)", "does not lead to"},
		{"tooltip with no line", `"src/Users/UserQuery.cs:9"`, `"src/Users/UserQuery.cs"`, "tooltip"},
		{"box that does not exist", "  click F1 href", "  click F9 href", "not a Functions box"},
		{"an input box", "  click F1 href", "  click I1 href", "click"},
		{"a click in another form", `click F3 href "`, `click F3 call "`, "click"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(body, c.old) {
				t.Fatalf("%q is not in the body", c.old)
			}
			r := Check(strings.Replace(body, c.old, c.new, 1), Options{})
			if r.OK() {
				t.Fatalf("a tampered link passed")
			}
			has(t, r, "diagram", c.want)
		})
	}
}

func TestABoxHasOneLink(t *testing.T) {
	body := linkedBody(t)
	line := ""
	for _, l := range strings.Split(body, "\n") {
		if strings.Contains(l, "click F1 ") {
			line = l
		}
	}
	r := Check(strings.Replace(body, line, line+"\n"+line, 1), Options{})
	has(t, r, "diagram", "two links")
}

func TestOtherLinksInADiagramStayBlocked(t *testing.T) {
	body := linkedBody(t)
	r := Check(strings.Replace(body, `F3["UserQuery.Get"]`, `F3["<a href='https://x'>UserQuery.Get</a>"]`, 1), Options{})
	if r.OK() {
		t.Fatal("an anchor tag in a label passed")
	}
}
