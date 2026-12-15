package gate

import (
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	dg "github.com/gagoar/pr-brief/internal/diagram"
	"github.com/gagoar/pr-brief/internal/theme"
)

func readDoc(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func firstMermaid(t *testing.T, doc, name string) string {
	t.Helper()
	m := regexp.MustCompile("(?s)```mermaid\n(.*?)\n```").FindStringSubmatch(doc)
	if m == nil {
		t.Fatalf("no mermaid example in %s", name)
	}
	return m[1]
}

func docFlow(t *testing.T) dg.Flow {
	t.Helper()
	data, err := os.ReadFile("../diagram/testdata/doc.flow.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := dg.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// The documented example must be exactly what `pr-brief diagram` prints, so the docs
// cannot drift from the code, and it must pass the gate.
func TestDocumentedExamplesAreTheToolsOutput(t *testing.T) {
	want, err := dg.Render(docFlow(t), theme.Default())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"../../README.md"} {
		got := firstMermaid(t, readDoc(t, path), path)
		if got != want {
			t.Errorf("%s: the example is not the tool's output.\n--- doc ---\n%s\n--- tool ---\n%s", path, got, want)
		}
		d := parseDiagram(got)
		if len(d.problems) > 0 {
			t.Errorf("%s: the example fails the gate: %v", path, d.problems)
		}
		if p := d.styleProblems(theme.Default()); len(p) > 0 {
			t.Errorf("%s: the example fails the style check: %v", path, p)
		}
	}
}

func TestDocumentedFlowJSONMatchesTheFixture(t *testing.T) {
	doc := readDoc(t, "../../plugin/skills/pr-brief/references/diagram-convention.md")
	m := regexp.MustCompile("(?s)```json\n(.*?)\n```").FindStringSubmatch(doc)
	if m == nil {
		t.Fatal("no flow JSON in diagram-convention.md")
	}
	var fromDoc dg.Flow
	if err := json.Unmarshal([]byte(m[1]), &fromDoc); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fromDoc, docFlow(t)) {
		t.Error("the flow JSON in diagram-convention.md differs from internal/diagram/testdata/doc.flow.json")
	}
}

func TestBodyTemplateUsesTheRealSectionNames(t *testing.T) {
	doc := readDoc(t, "../../plugin/skills/pr-brief/references/body-template.md")
	for _, want := range []string{"<!-- pr-brief:begin v1 style=ste+iceberg theme=github-dark -->", "## Brief", "## Change map", "## Review guide", "**What changed**", "**Read these first**", "**Review order**", "<!-- pr-brief:end -->"} {
		if !strings.Contains(doc, want) {
			t.Errorf("body-template.md lacks %q", want)
		}
	}
}

func TestDocsNameEveryBuiltInThemeAndTheFourSettings(t *testing.T) {
	readme := readDoc(t, "../../README.md")
	conv := readDoc(t, "../../plugin/skills/pr-brief/references/diagram-convention.md")
	for _, n := range theme.Names() {
		if !strings.Contains(readme, "`"+n+"`") || !strings.Contains(conv, "`"+n+"`") {
			t.Errorf("README and diagram-convention.md must both name the built-in theme %s", n)
		}
	}
	docs := map[string]string{
		"README.md":       readme,
		"SKILL.md":        readDoc(t, "../../plugin/skills/pr-brief/SKILL.md"),
		"convention.md":   readDoc(t, "../../plugin/skills/pr-brief/references/convention.md"),
		"convention.html": readDoc(t, "../../docs/convention.html"),
		"reference.html":  readDoc(t, "../../docs/reference.html"),
		"llms.txt":        readDoc(t, "../../docs/llms.txt"),
		"AGENTS.md":       readDoc(t, "../../AGENTS.md"),
		"the JSON schema": readDoc(t, "../../schema/pr-brief.schema.json"),
	}
	for name, doc := range docs {
		low := strings.ToLower(doc)
		for _, old := range []string{"two settings", "only two", "three settings", "only three", "there are three"} {
			if strings.Contains(low, old) {
				t.Errorf("%s still says %q; there are four settings", name, old)
			}
		}
		// Every place that lists the settings lists all four.
		for _, key := range []string{"improve.previous", "diagram.theme", "tickets.pattern"} {
			if strings.Contains(doc, "improve.previous") && !strings.Contains(doc, key) {
				t.Errorf("%s lists settings but leaves out %s", name, key)
			}
		}
	}
}

// The skill must find its binary outside the plugin (gh skill install, npx skills add),
// and say what to do when it cannot.
func TestSkillFindsTheBinaryOutsideThePlugin(t *testing.T) {
	skill := readDoc(t, "../../plugin/skills/pr-brief/SKILL.md")
	for _, want := range []string{"command -v pr-brief", "github.com/gagoar/pr-brief/releases", "SHA256SUMS", "Do not go on without it"} {
		if !strings.Contains(skill, want) {
			t.Errorf("SKILL.md step 0 lacks %q", want)
		}
	}
}

// Workflows that run the gate must check out the base commit, so a PR cannot edit its own rules.
func TestGateWorkflowsReadTheConfigFromTheBaseCommit(t *testing.T) {
	for _, p := range []string{"../../.github/workflows/pr-brief.yml", "../../examples/pr-brief-workflow.yml"} {
		if !strings.Contains(readDoc(t, p), "ref: ${{ github.event.pull_request.base.sha }}") {
			t.Errorf("%s must check out the base commit", p)
		}
	}
	if !strings.Contains(readDoc(t, "../../README.md"), "ref: ${{ github.event.pull_request.base.sha }}") {
		t.Error("the README workflow snippet must check out the base commit")
	}
}

// The process file in process.md must be one the tool accepts, so the docs cannot teach a file it refuses.
func TestDocumentedProcessJSONIsValid(t *testing.T) {
	doc := readDoc(t, "../../plugin/skills/pr-brief/references/process.md")
	// The fence sits inside a numbered list, so it is indented.
	m := regexp.MustCompile("(?s)```json\n(.*?)\n[ ]*```").FindStringSubmatch(doc)
	if m == nil {
		t.Fatal("no process JSON in process.md")
	}
	if _, err := dg.ParseProcess([]byte(m[1])); err != nil {
		t.Errorf("the process JSON in process.md is refused: %v", err)
	}
}
