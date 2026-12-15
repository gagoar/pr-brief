// Package gate validates a PR description against the pr-brief convention.
package gate

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/gagoar/pr-brief/internal/body"
	"github.com/gagoar/pr-brief/internal/convention"
	dg "github.com/gagoar/pr-brief/internal/diagram"
	"github.com/gagoar/pr-brief/internal/host"
	"github.com/gagoar/pr-brief/internal/links"
	"github.com/gagoar/pr-brief/internal/theme"
	"github.com/gagoar/pr-brief/internal/tickets"
)

// Finding is one failed check.
type Finding struct {
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// Result is the outcome of Check.
type Result struct {
	Findings   []Finding `json:"findings"`
	Warnings   []string  `json:"warnings,omitempty"`
	Skipped    bool      `json:"skipped,omitempty"`
	SkipReason string    `json:"skipReason,omitempty"`
	Style      string    `json:"style,omitempty"`
	Theme      string    `json:"theme,omitempty"`
	Format     string    `json:"format,omitempty"`
	// Process and Flows are the two parts of the Change map the begin marker names.
	Process string `json:"process,omitempty"`
	Flows   string `json:"flows,omitempty"`
}

// OK reports whether the body passes.
func (r Result) OK() bool { return len(r.Findings) == 0 }

func (r *Result) fail(rule, format string, a ...any) {
	r.Findings = append(r.Findings, Finding{rule, fmt.Sprintf(format, a...)})
}

// Parts is one layout of the Change map: the process view (on or off) and the flows
// (visible, folded or off).
type Parts struct{ Process, Flows string }

// LintFunc returns the hard STE100 violations found in prose.
type LintFunc func(prose string) []string

// Options controls Check.
type Options struct {
	// Style overrides the style recorded in the begin marker. Set it when a
	// repo config exists, so an author cannot weaken the gate by editing the marker.
	Style string
	// Theme is the theme the diagrams must use. Set it when a config names one, so an
	// author cannot choose a different look by editing the begin marker. When nil, the
	// built-in theme named in the marker is used.
	Theme *theme.Theme
	// Format is mermaid or ascii when a config sets it, so an author cannot draw the other
	// kind by editing the begin marker. Empty or auto accepts what the marker says.
	Format string
	// Parts lists the (process, flows) pairs a config allows, when a config sets diagram.layout.
	// An author cannot pick another layout by editing the begin marker. Empty accepts what the
	// marker says. A description with no process= and flows= means ("off", "visible").
	Parts []Parts
	Lint  LintFunc
	// Version is the version of this pr-brief. A description stamped by a newer one follows rules
	// that this gate does not know, so its findings are warnings here and CI, which runs the
	// current gate, decides. Empty or a dev build never downgrades.
	Version string
	// Host is where the PR lives: host.GitHub or host.AzureDevOps. It sets the length
	// limit. Empty means GitHub.
	Host string
	// Branch is the PR's branch. When its name holds a Jira or Linear key that the description
	// does not mention, the gate warns. It does not fail: a branch name can fool the match.
	Branch string
	// Tickets finds the ticket keys in the branch name. Nil means the built-in guess.
	Tickets *tickets.Finder
}

var (
	skipRe      = regexp.MustCompile(`(?m)^> pr-brief skipped:[ \t]*(.*)$`)
	noDiagramRe = regexp.MustCompile(`<!-- pr-brief:no-diagram:\s*(.*?)\s*-->`)
	sentenceRe  = regexp.MustCompile(`[.!?]+(\s+|$)`)
	sepCellRe   = regexp.MustCompile(`^:?-{1,}:?$`)
	seeFlowRe   = regexp.MustCompile(`(?i)^see flow (\d+)$`)
	refIDRe     = regexp.MustCompile(`^(?:I|O|Input |Output )\d+$`)
	boldRe      = regexp.MustCompile(`\*\*`)
)

// Check validates a whole PR description.
//
// A description that a newer pr-brief wrote may follow rules this gate does not know yet, so it would
// fail here for a reason that is not the author's. The newer tool stamps its version in the block. When
// that version is above o.Version, every finding except the length limit becomes a warning, and the
// current gate in CI decides. A body with no stamp, a dev build and an equal or older stamp are checked in full.
func Check(text string, o Options) Result {
	res := check(text, o)
	stamp := body.ToolVersion(body.WithoutFold(strings.ReplaceAll(text, "\r\n", "\n")))
	if stamp == "" || !versionLess(o.Version, stamp) || res.OK() {
		return res
	}
	var kept []Finding
	for _, f := range res.Findings {
		if f.Rule == "length" || f.Rule == "skip" {
			kept = append(kept, f)
			continue
		}
		res.Warnings = append(res.Warnings, fmt.Sprintf("[%s] %s (not enforced here: written by pr-brief %s, newer than this gate %s; update pr-brief, CI runs the current gate)", f.Rule, f.Message, stamp, o.Version))
	}
	res.Findings = kept
	return res
}

func check(text string, o Options) Result {
	var res Result
	text = strings.ReplaceAll(text, "\r\n", "\n")

	if n, limit := utf8.RuneCountInString(text), host.Limit(o.Host); n > limit {
		res.fail("length", "description is %d characters; %s rejects more than %d", n, host.Name(o.Host), limit)
	}

	find := o.Tickets
	if find == nil {
		find = tickets.Default
	}
	for _, t := range tickets.Missing(body.WithoutFold(text), find.FromBranch(o.Branch)) {
		res.Warnings = append(res.Warnings, fmt.Sprintf("the branch %q names %s, but the description does not. Jira and Linear link a PR by that key. Run `pr-brief tickets` to add it.", o.Branch, t.Key))
	}

	// The earlier author's text in a fold is not part of the description: it must not skip the gate.
	if m := skipRe.FindStringSubmatch(body.WithoutFold(text)); m != nil {
		reason := strings.TrimSpace(m[1])
		if reason == "" {
			res.fail("skip", "`> pr-brief skipped:` needs a reason after the colon")
			return res
		}
		res.Skipped, res.SkipReason = true, reason
		return res
	}

	desc := body.WithoutFold(text)
	m := body.FindMarkers(desc)
	if !m.Found {
		if body.HasAnyMarker(desc) {
			res.fail("markers", "the begin and end markers are broken; both `<!-- pr-brief:begin v1 style=... -->` and `%s` must be present, in that order", convention.End)
		} else {
			res.fail("markers", "no pr-brief description found; run /pr-brief (or add `%s <reason>` to skip this PR)", convention.SkipPrefix)
		}
		return res
	}
	if m.Version != "1" {
		res.fail("markers", "marker version v%s is not supported (expected v1)", m.Version)
	}
	if !isStyle(m.Style) {
		res.fail("markers", "style %q in the begin marker must be one of %s", m.Style, strings.Join(convention.Styles, ", "))
	}
	style := m.Style
	if o.Style != "" {
		style = o.Style
	}
	res.Style = style

	format := convention.FormatMermaid
	switch m.Format {
	case "", convention.FormatMermaid:
	case convention.FormatASCII:
		format = convention.FormatASCII
	default:
		res.fail("markers", "format %q in the begin marker must be %s or %s (or left out, which means %s)", m.Format, convention.FormatMermaid, convention.FormatASCII, convention.FormatMermaid)
	}
	if (o.Format == convention.FormatMermaid || o.Format == convention.FormatASCII) && o.Format != format {
		res.fail("markers", "the repo config sets diagram.format to %s, but the description is drawn as %s; run `pr-brief diagram` again and set the marker to match", o.Format, format)
	}
	res.Format = format

	process, flows := partsOf(m, &res, o.Parts)
	res.Process, res.Flows = process, flows

	var th *theme.Theme
	if format == convention.FormatMermaid || m.Theme != "" || o.Theme != nil {
		// An ASCII description has no colours, so its marker may leave the theme out.
		if th = resolveTheme(m, o, &res); th != nil {
			res.Theme = th.ID()
		}
	}

	checkPrevious(desc, m, &res)
	checkFold(text, &res)
	checkQuiet(text, &res)

	managed := desc[m.BeginIdx:m.EndIdx]
	lines := strings.Split(managed, "\n")
	secs := splitSections(lines, &res)
	if secs == nil {
		return res
	}

	var prose []string
	checkBrief(secs[convention.Sections[0]], &res, &prose)
	checkChangeMap(secs[convention.Sections[1]], &res, &prose, th, format, process, flows)
	checkReviewGuide(secs[convention.Sections[2]], &res, &prose)

	if style == convention.StyleSTE || style == convention.StyleSTEIceberg {
		if o.Lint == nil {
			res.Warnings = append(res.Warnings, "STE100 lint is not available; skipped the prose check")
		} else if len(prose) > 0 {
			for _, v := range o.Lint(strings.Join(prose, "\n\n")) {
				res.fail("ste", "%s", v)
			}
		}
	}
	return res
}

func isStyle(s string) bool {
	for _, v := range convention.Styles {
		if v == s {
			return true
		}
	}
	return false
}

func checkPrevious(text string, m body.Markers, res *Result) {
	if !strings.Contains(text, convention.PreviousOpen) {
		return
	}
	p, ok := body.FindPrevious(text)
	if !ok {
		res.fail("previous", "the `pr-brief:previous` block is malformed (needs the `v1 saved=...` header and the `%s` terminator)", convention.PreviousEnd)
		return
	}
	if p.Start < m.EndIdx {
		res.fail("previous", "the `pr-brief:previous` block must come after `%s`", convention.End)
	}
	if strings.Contains(p.Raw, "--") {
		res.fail("previous", "the `pr-brief:previous` block contains `--`, which would close the HTML comment early; encode it with `pr-brief body`")
	}
}

func checkFold(text string, res *Result) {
	if !strings.Contains(text, convention.FoldOpen) {
		return
	}
	f, ok := body.FindFold(text)
	if !ok {
		res.fail("previous", "the `pr-brief:fold` block is malformed (needs the `<details>` wrapper, the `v1 saved=...` header and the `%s` terminator)", convention.FoldEnd)
		return
	}
	if end := strings.Index(text, convention.End); end < 0 || f.Start < end {
		res.fail("previous", "the `pr-brief:fold` block must come after `%s`", convention.End)
	}
}

// checkQuiet checks the fold of a quiet description. The gate reads the same sections as always:
// this only makes sure the fold closes and renders.
func checkQuiet(text string, res *Result) {
	q, ok := body.FindQuiet(text)
	if !ok {
		return
	}
	if !q.Closed {
		res.fail("quiet", "the `<details>` fold must close with `</details>` on the last line before `%s`", convention.End)
	}
	if !q.Spaced {
		res.fail("quiet", "put a blank line after `</summary>`, or the host shows the Markdown inside the fold as plain text")
	}
}

type fenceState struct {
	in   bool
	lang string
}

// next updates the fence state for a line and reports whether the line is a fence
// marker line (open or close).
func (f *fenceState) next(line string) (marker bool) {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "```") {
		return false
	}
	if f.in {
		if t == "```" {
			f.in, f.lang = false, ""
			return true
		}
		return false
	}
	f.in, f.lang = true, strings.TrimSpace(strings.TrimPrefix(t, "```"))
	return true
}

func splitSections(lines []string, res *Result) map[string][]string {
	secs := map[string][]string{}
	var order []string
	cur := ""
	var fs fenceState
	for _, l := range lines {
		marker := fs.next(l)
		inside := fs.in || marker
		if !inside && strings.HasPrefix(l, "## ") {
			h := strings.TrimRight(l, " \t")
			cur = h
			order = append(order, h)
			if _, dup := secs[h]; dup {
				res.fail("sections", "section %q appears twice", h)
			}
			secs[h] = nil
			continue
		}
		if cur != "" {
			secs[cur] = append(secs[cur], l)
		}
	}
	// The end marker line ends up in the last section; drop it.
	if cur != "" {
		last := secs[cur]
		for len(last) > 0 && strings.TrimSpace(last[len(last)-1]) == convention.End {
			last = last[:len(last)-1]
		}
		secs[cur] = last
	}
	if strings.Join(order, "|") != strings.Join(convention.Sections, "|") {
		res.fail("sections", "sections must be exactly %s, in that order (found: %s)",
			strings.Join(convention.Sections, ", "), orNone(order))
		return nil
	}
	return secs
}

func checkBrief(lines []string, res *Result, prose *[]string) {
	var para []string
	blankAfter := false
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "<details>" { // a quiet description folds everything after the Brief
			break
		}
		if t == "" {
			if len(para) > 0 {
				blankAfter = true
			}
			continue
		}
		if blankAfter {
			res.fail("brief", "the Brief is one paragraph; found a second one")
			break
		}
		para = append(para, t)
	}
	if len(para) == 0 {
		res.fail("brief", "the Brief is empty")
		return
	}
	text := strings.Join(para, " ")
	n := len(sentenceRe.FindAllString(text, -1))
	if n == 0 {
		n = 1
	}
	if n > convention.MaxBriefSentences {
		res.fail("brief", "the Brief has %d sentences; the limit is %d", n, convention.MaxBriefSentences)
	}
	*prose = append(*prose, text)
}

type table struct {
	header []string
	rows   [][]string
	next   int // index of the first line after the table
}

func splitRow(line string) []string {
	t := strings.TrimSpace(line)
	t = strings.TrimPrefix(t, "|")
	t = strings.TrimSuffix(t, "|")
	t = strings.ReplaceAll(t, `\|`, "\x00")
	cells := strings.Split(t, "|")
	for i, c := range cells {
		cells[i] = strings.TrimSpace(strings.ReplaceAll(c, "\x00", "|"))
	}
	return cells
}

// parseTable reads a markdown table that starts at the first non-blank line at or after i.
func parseTable(lines []string, i int) (table, bool) {
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i+1 >= len(lines) || !strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
		return table{}, false
	}
	sep := splitRow(lines[i+1])
	for _, c := range sep {
		if !sepCellRe.MatchString(c) {
			return table{}, false
		}
	}
	t := table{header: splitRow(lines[i])}
	j := i + 2
	for j < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[j]), "|") {
		t.rows = append(t.rows, splitRow(lines[j]))
		j++
	}
	t.next = j
	return t, true
}

// partsOf reads the two parts of the Change map from the begin marker and checks them against the
// layouts a config allows. No process= and no flows= is the layout every description had before
// the parts existed: no process view, the flows visible.
func partsOf(m body.Markers, res *Result, allowed []Parts) (process, flows string) {
	process, flows = m.Process, m.Flows
	if process == "" {
		process = convention.ProcessOff
	}
	if flows == "" {
		flows = convention.FlowsVisible
	}
	ok := true
	if !slices.Contains(convention.ProcessModes, process) {
		res.fail("markers", "process=%s in the begin marker must be %s (or left out, which means %s)", process, strings.Join(convention.ProcessModes, " or "), convention.ProcessOff)
		ok = false
	}
	if !slices.Contains(convention.FlowModes, flows) {
		res.fail("markers", "flows=%s in the begin marker must be %s (or left out, which means %s)", flows, strings.Join(convention.FlowModes, ", "), convention.FlowsVisible)
		ok = false
	}
	if !ok {
		return process, flows
	}
	if process == convention.ProcessOff && flows == convention.FlowsOff {
		res.fail("markers", "process=off and flows=off leave nothing to draw; keep one on, or use `<!-- pr-brief:no-diagram: <reason> -->`")
	}
	if len(allowed) > 0 && !slices.Contains(allowed, Parts{process, flows}) {
		var want []string
		for _, a := range allowed {
			want = append(want, fmt.Sprintf("process=%s flows=%s", a.Process, a.Flows))
		}
		res.fail("layout", "the config sets diagram.layout, which allows %s; the begin marker says process=%s flows=%s. Draw the description again with `pr-brief assemble`, or change the layout setting", strings.Join(want, " or "), process, flows)
	}
	return process, flows
}

var summaryLineRe = regexp.MustCompile(`^<summary>.*</summary>$`)

func checkChangeMap(lines []string, res *Result, prose *[]string, th *theme.Theme, format, process, flows string) {
	ascii := format == convention.FormatASCII
	joined := strings.Join(lines, "\n")
	noDiagram := false
	if m := noDiagramRe.FindStringSubmatch(joined); m != nil {
		if strings.TrimSpace(m[1]) == "" {
			res.fail("diagram", "`pr-brief:no-diagram:` needs a reason")
		} else {
			noDiagram = true
		}
	}

	var fs fenceState
	heading, processHeading := false, false
	total, flowCount := 0, 0
	defined := map[string]int{} // ref id -> flow number that defined it

	// The parts of the Change map: the process view, and the flows in or out of a fold.
	processViews, flowsFolded, flowsOutside := 0, 0, 0
	depth, foldLine := 0, -1 // <details> depth outside code fences, and where the fold opens

	for i := 0; i < len(lines); i++ {
		l := lines[i]
		wasIn := fs.in
		marker := fs.next(l)
		if !wasIn && !marker && !fs.in {
			t := strings.TrimSpace(l)
			switch {
			case t == convention.ProcessHeading:
				processHeading = true
				if processViews > 0 || processHeadingSeen(lines[:i]) {
					res.fail("layout", "`%s` appears twice; a description has one process view", convention.ProcessHeading)
				}
				if flowCount > 0 {
					res.fail("layout", "`%s` must come before the first flow, so the whole process is the first thing a reader sees", convention.ProcessHeading)
				}
				continue
			case strings.HasPrefix(t, "<details"):
				if depth == 0 {
					foldLine = i
				}
				depth++
			case strings.Contains(t, "</details>"):
				depth--
			}
		}
		if !wasIn && !marker && strings.HasPrefix(l, "### ") {
			heading = true
		}
		if marker && !wasIn && processHeading {
			processHeading = false
			var src []string
			j := i + 1
			for ; j < len(lines); j++ {
				if strings.TrimSpace(lines[j]) == "```" {
					break
				}
				src = append(src, lines[j])
			}
			fs = fenceState{}
			processViews++
			if depth > 0 && flows == convention.FlowsFolded {
				res.fail("layout", "the Before and after view sits inside a fold; with flows=folded only the flows go in the drop-down")
			}
			i = checkProcess(lines, i, j, src, th, format, res, prose)
			continue
		}
		if !(marker && !wasIn && (fs.lang == "mermaid" || (ascii && fs.lang == convention.ASCIIFence))) {
			continue
		}
		isASCIIFence := fs.lang == convention.ASCIIFence

		// Collect the mermaid source.
		var src []string
		j := i + 1
		for ; j < len(lines); j++ {
			if strings.TrimSpace(lines[j]) == "```" {
				break
			}
			src = append(src, lines[j])
		}
		fs = fenceState{}
		total++
		label := fmt.Sprintf("diagram %d", total)
		inFold := depth > 0
		if !heading {
			res.fail("diagram", "%s has no `### Flow N: ...` heading above it", label)
		}
		heading = false

		var d *diagram
		wantLegend, legendKnown := "", false
		switch {
		case ascii && !isASCIIFence:
			res.fail("diagram", "%s is Mermaid, but the begin marker says format=ascii; run `pr-brief diagram --format ascii`, or change the marker", label)
			i = j
			continue
		case ascii:
			// The flow comment on the line above the fence is the truth the drawing is
			// checked against. The model draws the boxes. The gate checks that the boxes are
			// exactly the flow's boxes. It cannot check the lines between them.
			if i == 0 || !dg.IsFlowComment(lines[i-1]) {
				res.fail("diagram", "%s: the line directly above the drawing must be the flow comment `<!-- pr-brief:flow ... -->` that `pr-brief diagram --format ascii` prints", label)
				i = j
				continue
			}
			flow, err := dg.ParseFlowComment(lines[i-1])
			if err != nil {
				res.fail("diagram", "%s: the flow comment is not valid: %v. Run `pr-brief diagram --format ascii` and keep its comment line.", label, err)
				i = j
				continue
			}
			drawing := strings.Join(src, "\n")
			d = &diagram{kind: kindFlow}
			for _, p := range flow.Inputs {
				d.inputs = append(d.inputs, p.ID)
			}
			for _, p := range flow.Outputs {
				d.outputs = append(d.outputs, p.ID)
			}
			for _, p := range dg.WidthProblems(drawing) {
				res.fail("diagram", "%s: %s", label, p)
			}
			if strings.Contains(drawing, dg.Placeholder) {
				res.fail("diagram", "%s: the drawing is still the placeholder line; draw the boxes and arrows from the spec that `pr-brief diagram --format ascii` prints", label)
			}
			for _, p := range dg.CellProblems(flow, dg.Cells(drawing)) {
				res.fail("diagram", "%s: %s. Draw one box for each node of the flow, with its text exactly.", label, p)
			}
			wantLegend, legendKnown = dg.FlowASCIILegend(flow), true
		default:
			d = parseDiagram(strings.Join(src, "\n"))
			for _, p := range d.problems {
				res.fail("diagram", "%s: %s", label, p)
			}
			if th != nil && d.kind == kindFlow && len(d.problems) == 0 {
				for _, p := range d.styleProblems(*th) {
					res.fail("style", "%s: %s", label, p)
				}
			}
		}
		if d.kind == kindFlow {
			flowCount++
			if inFold {
				flowsFolded++
			} else {
				flowsOutside++
			}
			next := j + 1
			if len(d.problems) == 0 {
				want := wantLegend
				if !legendKnown {
					var classes []string
					for _, id := range d.order {
						if n := d.nodes[id]; n.column == "Functions" {
							classes = append(classes, n.class)
						}
					}
					want = dg.LegendLine(classes)
				}
				if next < len(lines) && strings.TrimSpace(lines[next]) == want {
					next++
				} else if want != "" {
					res.fail("diagram", "%s: the line directly under the chart must be the Legend: %s (run `pr-brief diagram`, which prints it)", label, want)
				}
			}
			t, ok := parseTable(lines, next)
			if !ok {
				res.fail("references", "%s: no References table (| Ref | What | Detail |) directly under the diagram", label)
				i = j
				continue
			}
			checkRefs(t, d, flowCount, label, defined, res, prose)
			i = t.next - 1
		} else {
			i = j
		}
	}

	if total > convention.MaxDiagrams {
		res.fail("diagram", "%d diagrams; the limit is %d (list the extra flows by name in the Review guide and consider splitting the PR)", total, convention.MaxDiagrams)
	}
	if total == 0 && processViews == 0 && !noDiagram {
		res.fail("diagram", "no diagram; add one per flow, or `<!-- pr-brief:no-diagram: <reason> -->` for a small or config-only PR")
	}
	checkParts(lines, res, process, flows, processViews, total, flowsFolded, flowsOutside, depth, foldLine)
}

// processHeadingSeen reports whether the process heading is already in lines, outside a code fence.
func processHeadingSeen(lines []string) bool {
	var fs fenceState
	for _, l := range lines {
		marker := fs.next(l)
		if !marker && !fs.in && strings.TrimSpace(l) == convention.ProcessHeading {
			return true
		}
	}
	return false
}

// checkParts holds the Change map to the two parts the begin marker names.
func checkParts(lines []string, res *Result, process, flows string, processViews, flowDiagrams, flowsFolded, flowsOutside, depth, foldLine int) {
	switch {
	case process == convention.ProcessOn && processViews == 0:
		res.fail("layout", "the begin marker says process=on, so the Change map must open with `%s` and its diagram (`pr-brief diagram --process`). For a PR with no process of %d steps or more, write the description without process=on", convention.ProcessHeading, convention.MinProcessSteps)
	case process != convention.ProcessOn && processViews > 0:
		res.fail("layout", "the description has a `%s` view, but the begin marker says process=%s; write process=on in the marker", convention.ProcessHeading, process)
	}
	switch flows {
	case convention.FlowsOff:
		if flowDiagrams > 0 {
			res.fail("layout", "the begin marker says flows=off, but the Change map holds %d flow diagram(s)", flowDiagrams)
		}
	case convention.FlowsVisible:
		if flowsFolded > 0 {
			res.fail("layout", "the begin marker says flows=visible, but %d flow diagram(s) sit inside a `<details>` fold; write flows=folded in the marker, or take the fold out", flowsFolded)
		}
	case convention.FlowsFolded:
		if flowsOutside > 0 {
			res.fail("layout", "the begin marker says flows=folded, but %d flow diagram(s) sit outside the `<details>` fold. Run `pr-brief assemble`, which wraps the flows", flowsOutside)
		}
		if depth != 0 {
			res.fail("layout", "a `<details>` in the Change map does not close before the Review guide; the fold must end with `</details>`")
		}
		if foldLine >= 0 && flowsFolded > 0 {
			if foldLine+1 >= len(lines) || !summaryLineRe.MatchString(strings.TrimSpace(lines[foldLine+1])) {
				res.fail("layout", "the line after `<details>` must be `<summary>...</summary>`")
			} else if foldLine+2 >= len(lines) || strings.TrimSpace(lines[foldLine+2]) != "" {
				res.fail("layout", "put a blank line after `</summary>`, or the host shows the Markdown inside the fold as plain text")
			}
		}
	}
}

// checkProcess checks the Before and after view whose fence opens at lines[i] and closes at
// lines[j]. The hidden process comment on the line above is the truth. A Mermaid chart must be
// exactly what `pr-brief diagram --process` draws for it. A plain-text drawing must hold exactly
// its boxes. It returns the index of the last line it read.
func checkProcess(lines []string, i, j int, src []string, th *theme.Theme, format string, res *Result, prose *[]string) int {
	const label = "the Before and after view"
	ascii := format == convention.FormatASCII
	lang := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), "```"))
	if i == 0 || !dg.IsProcessComment(lines[i-1]) {
		res.fail("diagram", "%s: the line directly above the chart must be the process comment `<!-- pr-brief:process ... -->` that `pr-brief diagram --process` prints", label)
		return j
	}
	proc, err := dg.ParseProcessComment(lines[i-1])
	if err != nil {
		res.fail("diagram", "%s: the process comment is not valid: %v. Run `pr-brief diagram --process` and keep its comment line.", label, err)
		return j
	}
	wantLegend := ""
	switch {
	case ascii && lang != convention.ASCIIFence:
		res.fail("diagram", "%s is Mermaid, but the begin marker says format=ascii; run `pr-brief diagram --process FILE --format ascii`, or change the marker", label)
		return j
	case !ascii && lang != "mermaid":
		res.fail("diagram", "%s must be a `mermaid` fence (the begin marker has no format=ascii)", label)
		return j
	case ascii:
		drawing := strings.Join(src, "\n")
		for _, p := range dg.WidthProblems(drawing) {
			res.fail("diagram", "%s: %s", label, p)
		}
		if strings.Contains(drawing, dg.Placeholder) {
			res.fail("diagram", "%s: the drawing is still the placeholder line; draw the boxes and arrows from the spec that `pr-brief diagram --process FILE --format ascii` prints", label)
		}
		for _, p := range dg.ProcessCellProblems(proc, dg.Cells(drawing)) {
			res.fail("diagram", "%s: %s. Draw one box for each step, with its text exactly.", label, p)
		}
		wantLegend = dg.ProcessASCIILegend(proc)
	default:
		if th != nil {
			want, err := dg.RenderProcess(proc, *th)
			if err != nil {
				res.fail("diagram", "%s: %v", label, err)
			} else if got := strings.TrimSpace(strings.Join(src, "\n")); got != want {
				res.fail("style", "%s is not what `pr-brief diagram --process` draws for the process comment above it with theme %s. Run it again and paste its output; do not edit the chart.", label, th.ID())
			}
		}
		wantLegend = dg.ProcessLegend(proc)
	}
	next := j + 1
	if next < len(lines) && strings.TrimSpace(lines[next]) == wantLegend {
		next++
	} else if wantLegend != "" {
		res.fail("diagram", "%s: the line directly under the chart must be the Legend: %s (`pr-brief diagram --process` prints it)", label, wantLegend)
	}
	t, ok := parseTable(lines, next)
	if !ok || len(t.header) < 3 || !strings.EqualFold(t.header[0], "step") || !strings.EqualFold(t.header[1], "before") || !strings.EqualFold(t.header[2], "after") {
		res.fail("references", "%s: needs a table with the columns Step | Before | After directly under the Legend, one row for each step that changed", label)
		return j
	}
	if len(t.rows) == 0 {
		res.fail("references", "%s: the Step | Before | After table has no rows; write one for each step that changed", label)
	}
	for n, r := range t.rows {
		if len(r) < 3 || r[0] == "" || r[1] == "" || r[2] == "" {
			res.fail("references", "%s: row %d of the Step | Before | After table needs all three cells (write `-` when the step did not exist)", label, n+1)
			continue
		}
		for _, c := range r[1:] {
			if c != "-" {
				*prose = append(*prose, c)
			}
		}
	}
	return t.next - 1
}

func checkRefs(t table, d *diagram, flow int, label string, defined map[string]int, res *Result, prose *[]string) {
	if len(t.header) < 3 || !strings.EqualFold(t.header[0], "ref") {
		res.fail("references", "%s: the table under the diagram must have the columns Ref | What | Detail", label)
		return
	}
	used := map[string]bool{}
	for _, id := range d.inputs {
		used[id] = true
	}
	for _, id := range d.outputs {
		used[id] = true
	}
	local := map[string]bool{}
	for _, r := range t.rows {
		if len(r) < 3 {
			res.fail("references", "%s: a References row needs three cells (Ref | What | Detail)", label)
			continue
		}
		id, what, detail := r[0], r[1], r[2]
		if !refIDRe.MatchString(id) {
			res.fail("references", "%s: %q is not a reference id (Input 1, Output 1, ...)", label, id)
			continue
		}
		id = shortRef(id)
		if !used[id] {
			res.fail("references", "%s: %s has a row but is not used in the diagram above it", label, id)
		}
		if m := seeFlowRe.FindStringSubmatch(what); m != nil {
			var n int
			fmt.Sscanf(m[1], "%d", &n)
			if defined[id] != n || n >= flow {
				res.fail("references", "%s: %s points at Flow %d, which does not define it", label, id, n)
			}
			local[id] = true
			continue
		}
		if prev, dup := defined[id]; dup {
			res.fail("references", "%s: %s is already defined in Flow %d; an id means one thing everywhere (use `see Flow %d`)", label, id, prev, prev)
			continue
		}
		if what == "" || detail == "" {
			res.fail("references", "%s: %s needs both What and Detail", label, id)
		}
		defined[id] = flow
		local[id] = true
		if detail != "" {
			*prose = append(*prose, detail)
		}
	}
	for _, id := range append(append([]string{}, d.inputs...), d.outputs...) {
		if !local[id] && defined[id] == 0 {
			res.fail("references", "%s: %s is in the diagram but has no References row", label, id)
		} else if !local[id] {
			res.fail("references", "%s: %s is in the diagram; add a row `| %s | see Flow %d | |`", label, id, id, defined[id])
		}
	}
}

func checkReviewGuide(lines []string, res *Result, prose *[]string) {
	state := ""
	sawChanged, sawRead, sawOrder := false, false, false
	inDetails := false
	var fs fenceState

	for i := 0; i < len(lines); i++ {
		l := lines[i]
		t := strings.TrimSpace(l)
		if fs.next(l) || fs.in {
			continue
		}
		if strings.Contains(t, "<details") {
			inDetails = true
		}
		if inDetails {
			if strings.Contains(t, "</details>") {
				inDetails = false
			}
			continue
		}
		switch {
		case strings.Contains(t, "**What changed**"):
			state, sawChanged = "changed", true
			if rest := afterLabel(t, "**What changed**"); rest != "" {
				*prose = append(*prose, rest)
			}
			continue
		case strings.Contains(t, "**Read these first**"):
			state, sawRead = "read", true
			tb, ok := parseTable(lines, i+1)
			if !ok {
				res.fail("review", "**Read these first** must be followed by a table (| File | Why it is delicate | What to check |)")
				continue
			}
			if len(tb.header) < 3 {
				res.fail("review", "the Read-these-first table needs three columns: File | Why it is delicate | What to check")
			}
			if n := len(tb.rows); n < convention.MinReadRows || n > convention.MaxReadRows {
				res.fail("review", "the Read-these-first table has %d rows; it needs %d to %d", n, convention.MinReadRows, convention.MaxReadRows)
			}
			for n, r := range tb.rows {
				if len(r) == 0 {
					continue
				}
				switch path, target, linked := links.Parse(r[0]); {
				case path == "":
					res.fail("review", "Read-these-first row %d: write the file as `path/to/file` in code font (then run `pr-brief links` to link it)", n+1)
				case !linked:
					res.fail("review", "Read-these-first row %d: `%s` must be a link, so a reviewer opens it from the description. Run `pr-brief links --body <file>`", n+1, path)
				case !links.Valid(path, target):
					res.fail("review", "Read-these-first row %d: the link for `%s` does not point at that file, or it is pinned to a commit, a range of commits or an older iteration, which newer commits replace. Run `pr-brief links --body <file>`", n+1, path)
				}
				for _, c := range r[min(1, len(r)):] {
					if c != "" {
						*prose = append(*prose, c)
					}
				}
			}
			i = tb.next - 1
			continue
		case strings.Contains(t, "**Review order**"):
			state, sawOrder = "order", true
			if rest := afterLabel(t, "**Review order**"); rest != "" {
				*prose = append(*prose, rest)
			}
			continue
		}
		if t == "" || strings.HasPrefix(t, "<") || strings.HasPrefix(t, "|") {
			continue
		}
		if state == "changed" || state == "order" {
			*prose = append(*prose, strings.TrimSpace(boldRe.ReplaceAllString(t, "")))
		}
	}
	if !sawChanged {
		res.fail("review", "the Review guide needs a **What changed** part")
	}
	if !sawRead {
		res.fail("review", "the Review guide needs a **Read these first** table")
	}
	if !sawOrder {
		res.fail("review", "the Review guide needs a **Review order** line")
	}
}

func afterLabel(line, label string) string {
	i := strings.Index(line, label)
	rest := strings.TrimSpace(line[i+len(label):])
	rest = strings.TrimSpace(strings.TrimLeft(rest, ":"))
	return strings.TrimSpace(boldRe.ReplaceAllString(rest, ""))
}

// resolveTheme picks the theme the diagrams are checked against. A configured theme
// wins over the marker. Without one, the marker must name a built-in theme.
func resolveTheme(m body.Markers, o Options, res *Result) *theme.Theme {
	if o.Theme != nil {
		return o.Theme
	}
	switch {
	case m.Theme == "":
		res.fail("markers", "the begin marker has no theme; write `<!-- pr-brief:begin v1 style=%s theme=%s -->`", m.Style, theme.DefaultName)
	case theme.IsBuiltin(m.Theme):
		t, _ := theme.Get(m.Theme)
		return &t
	default:
		res.fail("markers", "the description uses theme %q, which is not built in; the gate can only check it when the repo config names the theme file (diagram.theme)", m.Theme)
	}
	return nil
}

// shortRef turns the table's "Input 1" into the id "I1". The short form is accepted too.
func shortRef(id string) string {
	if n, ok := strings.CutPrefix(id, "Input "); ok {
		return "I" + n
	}
	if n, ok := strings.CutPrefix(id, "Output "); ok {
		return "O" + n
	}
	return id
}
