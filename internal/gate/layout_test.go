package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gagoar/pr-brief/internal/body"
	"github.com/gagoar/pr-brief/internal/convention"
	dg "github.com/gagoar/pr-brief/internal/diagram"
	"github.com/gagoar/pr-brief/internal/theme"
)

func testProcess(t *testing.T) dg.Process {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "diagram", "testdata", "process.flow.json"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := dg.ParseProcess(data)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

const processTable = "| Step | Before | After |\n|---|---|---|\n" +
	"| Invite link | The link was plain and never expired. | The code is one-time and expires. |\n" +
	"| Delivery | The mailer got a plain link. | The mailer gets the code and an event. |\n\n"

// processPart is what `pr-brief diagram --process` and the table give: the comment, the chart,
// the Legend and the table.
func processPart(t *testing.T, th theme.Theme) string {
	t.Helper()
	p := testProcess(t)
	src, err := dg.RenderProcess(p, th)
	if err != nil {
		t.Fatal(err)
	}
	return convention.ProcessHeading + "\n" + dg.ProcessComment(p) + "\n```mermaid\n" + src + "\n```\n" + dg.ProcessLegend(p) + "\n\n" + processTable
}

const flowsFold = "<details>\n<summary>Flows (1): the changed code behind each step</summary>\n\n"

// layoutBody builds the good body with the two parts of the Change map. The flow part is the
// good body's own Flow 1. flows is visible, folded or off; process is on or off.
func layoutBody(t *testing.T, process, flows string) string {
	t.Helper()
	s := good
	start := strings.Index(s, "### Flow 1")
	end := strings.Index(s, "## Review guide")
	flowPart := s[start:end]
	var part string
	if process == "on" {
		part += processPart(t, theme.Default())
	}
	switch flows {
	case "visible":
		part += flowPart
	case "folded":
		part += flowsFold + flowPart + "</details>\n\n"
	}
	s = s[:start] + part + s[end:]
	marker := "theme=github-dark"
	s = strings.Replace(s, marker+" -->", marker+" process="+process+" flows="+flows+" -->", 1)
	return s
}

func noLayoutFindings(t *testing.T, name, text string, o Options) {
	t.Helper()
	if r := Check(text, o); !r.OK() {
		t.Errorf("%s failed: %+v", name, r.Findings)
	}
}

func TestEveryAllowedCombinationOfPartsPasses(t *testing.T) {
	for _, c := range [][2]string{{"on", "folded"}, {"on", "visible"}, {"on", "off"}, {"off", "folded"}, {"off", "visible"}} {
		noLayoutFindings(t, c[0]+" + "+c[1], layoutBody(t, c[0], c[1]), Options{})
	}
}

func TestBothPartsOffIsRefused(t *testing.T) {
	text := layoutBody(t, "off", "visible")
	text = strings.Replace(text, "process=off flows=visible", "process=off flows=off", 1)
	has(t, Check(text, Options{}), "markers", "leave nothing to draw")
}

func TestOldMarkersMeanNoProcessViewAndVisibleFlows(t *testing.T) {
	r := Check(good, Options{})
	if !r.OK() || r.Process != "off" || r.Flows != "visible" {
		t.Errorf("old body: process %q flows %q findings %+v", r.Process, r.Flows, r.Findings)
	}
}

func TestMarkerValuesAreChecked(t *testing.T) {
	bad := strings.Replace(layoutBody(t, "on", "folded"), "process=on flows=folded", "process=maybe flows=hidden", 1)
	r := Check(bad, Options{})
	has(t, r, "markers", "process=maybe")
	has(t, r, "markers", "flows=hidden")
}

func TestTheMarkerAndTheViewMustAgree(t *testing.T) {
	// process=on, and the Change map has no view.
	noView := layoutBody(t, "off", "folded")
	noView = strings.Replace(noView, "process=off", "process=on", 1)
	has(t, Check(noView, Options{}), "layout", "must open with `### Before and after`")
	// process=off, and the Change map has a view.
	view := strings.Replace(layoutBody(t, "on", "folded"), "process=on", "process=off", 1)
	has(t, Check(view, Options{}), "layout", "process=off")
}

func TestFlowsMustMatchTheirFold(t *testing.T) {
	// flows=folded, and the flows are outside the fold.
	unfolded := strings.Replace(layoutBody(t, "on", "folded"), flowsFold, "", 1)
	unfolded = strings.Replace(unfolded, "</details>\n\n## Review guide", "## Review guide", 1)
	has(t, Check(unfolded, Options{}), "layout", "sit outside the `<details>` fold")
	// flows=visible, and the flows sit in a fold.
	folded := strings.Replace(layoutBody(t, "on", "folded"), "flows=folded", "flows=visible", 1)
	has(t, Check(folded, Options{}), "layout", "flows=visible")
	// flows=off, and a flow is there.
	has(t, Check(strings.Replace(layoutBody(t, "on", "folded"), "flows=folded", "flows=off", 1), Options{}), "layout", "flows=off")
}

func TestTheFoldMustCloseAndRender(t *testing.T) {
	open := layoutBody(t, "on", "folded")
	open = strings.Replace(open, "</details>\n\n## Review guide", "\n## Review guide", 1)
	has(t, Check(open, Options{}), "layout", "does not close before the Review guide")

	tight := strings.Replace(layoutBody(t, "on", "folded"), "</summary>\n\n", "</summary>\n", 1)
	has(t, Check(tight, Options{}), "layout", "blank line after `</summary>`")

	noSummary := strings.Replace(layoutBody(t, "on", "folded"), "<summary>Flows (1): the changed code behind each step</summary>\n\n", "Flows\n\n", 1)
	has(t, Check(noSummary, Options{}), "layout", "<summary>")
}

func TestTheProcessViewComesFirstAndOnceAndOutsideTheFold(t *testing.T) {
	th := theme.Default()
	first := layoutBody(t, "on", "visible")
	// After the flow.
	i := strings.Index(first, convention.ProcessHeading)
	j := strings.Index(first, "### Flow 1")
	k := strings.Index(first, "## Review guide")
	after := first[:i] + first[j:k] + first[i:j] + first[k:]
	has(t, Check(after, Options{}), "layout", "must come before the first flow")
	// Twice.
	twice := strings.Replace(first, "### Flow 1", processPart(t, th)+"### Flow 1", 1)
	has(t, Check(twice, Options{}), "layout", "appears twice")
	// Inside the fold.
	inFold := layoutBody(t, "on", "folded")
	inFold = strings.Replace(inFold, flowsFold, "", 1)
	inFold = strings.Replace(inFold, "### Flow 1", flowsFold+"### Flow 1", 1)
	inFold = strings.Replace(inFold, processPart(t, th), "", 1)
	inFold = strings.Replace(inFold, flowsFold, flowsFold+processPart(t, th), 1)
	has(t, Check(inFold, Options{}), "layout", "inside a fold")
}

func TestTheChartIsTheOneTheToolDraws(t *testing.T) {
	text := layoutBody(t, "on", "folded")
	has(t, Check(strings.Replace(text, `A4["Make a one-time code"]:::added`, `A4["Make a one-time code"]:::riskadded`, 1), Options{}), "style", "is not what `pr-brief diagram --process` draws")
	has(t, Check(strings.Replace(text, "classDef added fill:#12221d", "classDef added fill:#1f6feb", 1), Options{}), "style", "is not what")

	// Another theme.
	light, _ := theme.Get("github-light")
	p := testProcess(t)
	lightSrc, _ := dg.RenderProcess(p, light)
	darkSrc, _ := dg.RenderProcess(p, theme.Default())
	has(t, Check(strings.Replace(text, darkSrc, lightSrc, 1), Options{}), "style", "is not what")
}

func TestTheProcessCommentIsRequiredAndMustBeValid(t *testing.T) {
	text := layoutBody(t, "on", "folded")
	comment := dg.ProcessComment(testProcess(t))
	has(t, Check(strings.Replace(text, comment+"\n", "", 1), Options{}), "diagram", "process comment")
	has(t, Check(strings.Replace(text, comment, "<!-- pr-brief:process nonsense -->", 1), Options{}), "diagram", "not valid")
}

func TestTheProcessViewNeedsItsLegendAndTable(t *testing.T) {
	text := layoutBody(t, "on", "folded")
	legend := dg.ProcessLegend(testProcess(t))
	has(t, Check(strings.Replace(text, legend+"\n\n", "", 1), Options{}), "diagram", "Legend")
	has(t, Check(strings.Replace(text, processTable, "", 1), Options{}), "references", "Step | Before | After")
	has(t, Check(strings.Replace(text, "| Step | Before | After |\n|---|---|---|\n| Invite link | The link was plain and never expired. | The code is one-time and expires. |\n| Delivery | The mailer got a plain link. | The mailer gets the code and an event. |",
		"| Step | Before | After |\n|---|---|---|", 1), Options{}), "references", "no rows")
	has(t, Check(strings.Replace(text, "| The code is one-time and expires. |", "| |", 1), Options{}), "references", "all three cells")
}

func TestTheProcessTableIsHeldToTheProseStyle(t *testing.T) {
	text := layoutBody(t, "on", "folded")
	lint := func(prose string) []string {
		if strings.Contains(prose, "The code is one-time and expires.") {
			return []string{"hard violation"}
		}
		return nil
	}
	has(t, Check(text, Options{Lint: lint}), "ste", "hard violation")
}

func TestAConfigAllowsOnlyItsOwnLayouts(t *testing.T) {
	bigPicture := []Parts{{"on", "folded"}, {"off", "visible"}}
	codeFirst := []Parts{{"off", "visible"}}
	custom := []Parts{{"on", "visible"}}

	noLayoutFindings(t, "big-picture config, big-picture body", layoutBody(t, "on", "folded"), Options{Parts: bigPicture})
	// The documented fallback: a PR with no process of three steps is written the old way.
	noLayoutFindings(t, "big-picture config, fallback body", good, Options{Parts: bigPicture})
	has(t, Check(layoutBody(t, "on", "visible"), Options{Parts: bigPicture}), "layout", "allows process=on flows=folded or process=off flows=visible")
	has(t, Check(layoutBody(t, "on", "folded"), Options{Parts: codeFirst}), "layout", "process=off flows=visible")
	noLayoutFindings(t, "code-first config, old body", good, Options{Parts: codeFirst})
	noLayoutFindings(t, "custom config, its own parts", layoutBody(t, "on", "visible"), Options{Parts: custom})
	has(t, Check(good, Options{Parts: custom}), "layout", "process=on flows=visible")
	// No config: the marker decides.
	noLayoutFindings(t, "no config", layoutBody(t, "on", "off"), Options{})
}

func TestAQuietBodyMayHoldBothParts(t *testing.T) {
	text := layoutBody(t, "on", "folded")
	m := body.FindMarkers(text)
	wrapped, err := body.WrapQuiet(text[m.BeginIdx:m.EndIdx], "Change map and review guide")
	if err != nil {
		t.Fatal(err)
	}
	noLayoutFindings(t, "quiet + big-picture", text[:m.BeginIdx]+wrapped+text[m.EndIdx:], Options{})
}

// --- plain text ---

func processDrawing(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "diagram", "testdata", "drawings", "process.txt"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimRight(string(data), "\n")
}

// asciiLayout is layoutBody drawn as plain text: the process comment, the drawing, the Legend
// line, and format=ascii in the begin marker.
func asciiLayout(t *testing.T) string {
	t.Helper()
	text := layoutBody(t, "on", "folded")
	p := testProcess(t)
	src, _ := dg.RenderProcess(p, theme.Default())
	text = strings.Replace(text, "```mermaid\n"+src+"\n```", "```text\n"+processDrawing(t)+"\n```", 1)
	text = strings.Replace(text, dg.ProcessLegend(p), dg.ProcessASCIILegend(p), 1)
	// The flow, as plain text too.
	text = strings.Replace(text, "```mermaid\n"+render(theme.Default())+"\n```", dg.FlowComment(testFlow)+"\n```text\n"+drawingFor(t)+"\n```", 1)
	text = strings.Replace(text, dg.FlowLegend(testFlow), dg.FlowASCIILegend(testFlow), 1)
	return strings.Replace(text, "theme=github-dark process=on", "theme=github-dark format=ascii process=on", 1)
}

func TestPlainTextProcessViewPasses(t *testing.T) {
	noLayoutFindings(t, "plain-text big-picture", asciiLayout(t), Options{})
}

func TestPlainTextProcessBoxesAreChecked(t *testing.T) {
	text := asciiLayout(t)
	has(t, Check(strings.Replace(text, "| + Make a one-time code |", "|                        |", 1), Options{}), "diagram", "+ Make a one-time code")
	has(t, Check(strings.Replace(text, "| ~ Store code with expiry |", "| ~ Store code with expiry |\n| ? Mystery step |", 1), Options{}), "diagram", "not in the process")
	has(t, Check(strings.Replace(text, processDrawing(t), dg.Placeholder, 1), Options{}), "diagram", "placeholder")
}

func TestPlainTextRefusesAMermaidProcessView(t *testing.T) {
	text := strings.Replace(layoutBody(t, "on", "folded"), "theme=github-dark process=on", "theme=github-dark format=ascii process=on", 1)
	has(t, Check(text, Options{}), "diagram", "is Mermaid, but the begin marker says format=ascii")
}

func TestAMermaidDescriptionRefusesAPlainTextProcessView(t *testing.T) {
	text := strings.Replace(asciiLayout(t), " format=ascii", "", 1)
	has(t, Check(text, Options{}), "diagram", "must be a `mermaid` fence")
}
