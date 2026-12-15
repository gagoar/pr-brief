package body

import (
	"strings"
	"testing"
)

const flowsDoc = `<!-- pr-brief:begin v1 style=ste theme=github-dark process=on flows=folded -->
## Brief
One sentence.

## Change map
### Before and after
<!-- pr-brief:process x -->
` + "```mermaid\ngraph LR\n### not a heading\n```" + `
| Step | Before | After |
|---|---|---|

### Flow 1: Input 1 -> a
body one

### Flow 2: Input 2 -> b
body two

## Review guide
**Size**: 3 files
<!-- pr-brief:end -->
`

func TestWrapFlowsFoldsTheFlowsAndNothingElse(t *testing.T) {
	got, ok := WrapFlows(flowsDoc)
	if !ok {
		t.Fatal("expected a fold")
	}
	want := "| Step | Before | After |\n|---|---|---|\n\n<details>\n" + FlowsFoldSummary(2) + "\n\n### Flow 1: Input 1 -> a\nbody one\n\n### Flow 2: Input 2 -> b\nbody two\n\n</details>\n\n## Review guide"
	if !strings.Contains(got, want) {
		t.Errorf("fold is wrong:\n%s", got)
	}
	if strings.Index(got, "### Before and after") > strings.Index(got, "<details>") {
		t.Error("the Before and after view must stay above the fold")
	}
}

func TestWrapFlowsIsIdempotent(t *testing.T) {
	once, _ := WrapFlows(flowsDoc)
	twice, ok := WrapFlows(once)
	if ok || twice != once {
		t.Error("a second wrap must change nothing")
	}
}

func TestWrapFlowsLeavesADescriptionWithoutFlows(t *testing.T) {
	doc := strings.Replace(flowsDoc, "### Flow 1: Input 1 -> a\nbody one\n\n### Flow 2: Input 2 -> b\nbody two\n\n", "", 1)
	if got, ok := WrapFlows(doc); ok || got != doc {
		t.Error("no flow, no fold")
	}
}

func TestWrapFlowsReadsTheMarkers(t *testing.T) {
	m := FindMarkers(flowsDoc)
	if !m.Found || m.Process != "on" || m.Flows != "folded" {
		t.Errorf("markers = %+v", m)
	}
	old := FindMarkers("<!-- pr-brief:begin v1 style=ste theme=github-dark format=ascii -->\n<!-- pr-brief:end -->")
	if old.Process != "" || old.Flows != "" || old.Format != "ascii" {
		t.Errorf("an old marker = %+v", old)
	}
}
