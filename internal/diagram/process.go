package diagram

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gagoar/pr-brief/internal/convention"
	"github.com/gagoar/pr-brief/internal/theme"
)

// The process view is the "Before and after" chart: the whole process a PR changes (a
// pipeline, a job, a request path), drawn twice. The flows show how the changed code
// connects. This view shows what the whole thing did before and does now.
//
// Like a flow, it is drawn by the tool from a small JSON file, and the gate recomputes it.
// Unlike a flow, the true process travels in a hidden comment above the chart, in both
// formats. The gate reads the comment, draws the chart again and compares the text, so it
// needs no Mermaid parser.

// Process step kinds. A step is a box, a start or an end is a stadium, a decision is a diamond.
const (
	KindStep     = "step"
	KindStart    = "start"
	KindDecision = "decision"
	KindEnd      = "end"
)

// PNode is one step of a pane.
type PNode struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Kind   string `json:"kind,omitempty"`   // step (default) | start | decision | end
	Status string `json:"status,omitempty"` // Before: context | modified | removed. After: context | modified | added
}

// PEdge joins two steps of the same pane. Label is the answer of a decision, such as `yes`.
type PEdge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
}

// Pane is the process as it was (Before) or as it is now (After).
type Pane struct {
	Nodes []PNode `json:"nodes"`
	Edges []PEdge `json:"edges"`
}

// Process is the input of RenderProcess.
type Process struct {
	Version int  `json:"version,omitempty"`
	Before  Pane `json:"before"`
	After   Pane `json:"after"`
}

var (
	beforeIDRe = regexp.MustCompile(`^B\d+$`)
	afterIDRe  = regexp.MustCompile(`^A\d+$`)
	// badLabelChars would break a Mermaid label, or let a label carry markup.
	badLabelChars = "()<>\"#\\`"
	maxEdgeLabel  = 12
)

// ParseProcess reads a process file. Unknown keys are errors.
func ParseProcess(data []byte) (Process, error) {
	var p Process
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return Process{}, fmt.Errorf("invalid process: %w", err)
	}
	if dec.More() {
		return Process{}, errors.New("invalid process: trailing data after the JSON value")
	}
	if p.Version != 0 && p.Version != 1 {
		return Process{}, fmt.Errorf("invalid process: version %d is not supported", p.Version)
	}
	p = p.normalized()
	return p, p.Validate()
}

// normalized fills the kind and status a file may leave out: a step, and an unchanged one.
func (p Process) normalized() Process {
	fill := func(pane Pane) Pane {
		out := Pane{Edges: pane.Edges}
		for _, n := range pane.Nodes {
			if n.Kind == "" {
				n.Kind = KindStep
			}
			if n.Status == "" {
				n.Status = "context"
			}
			out.Nodes = append(out.Nodes, n)
		}
		return out
	}
	p.Before, p.After = fill(p.Before), fill(p.After)
	return p
}

// Validate checks ids, kinds, statuses, references and the limits of the convention.
func (p Process) Validate() error {
	if err := p.Before.validate("before", beforeIDRe, []string{"context", "modified", "removed"}); err != nil {
		return err
	}
	if err := p.After.validate("after", afterIDRe, []string{"context", "modified", "added"}); err != nil {
		return err
	}
	if n := len(p.After.Nodes); n < convention.MinProcessSteps {
		return fmt.Errorf("invalid process: the after pane has %d steps; a process view needs at least %d (a shorter process is already clear from the flows)", n, convention.MinProcessSteps)
	}
	changed := false
	for _, pane := range []Pane{p.Before, p.After} {
		for _, n := range pane.Nodes {
			if n.Status != "context" {
				changed = true
			}
		}
	}
	if !changed {
		return errors.New("invalid process: no step is added, modified or removed, so the view shows no change")
	}
	return nil
}

func (pane Pane) validate(name string, idRe *regexp.Regexp, statuses []string) error {
	if len(pane.Nodes) == 0 {
		return fmt.Errorf("invalid process: the %s pane has no steps", name)
	}
	if len(pane.Nodes) > convention.MaxProcessNodes {
		return fmt.Errorf("invalid process: the %s pane has %d steps; the limit is %d", name, len(pane.Nodes), convention.MaxProcessNodes)
	}
	if len(pane.Edges) > convention.MaxProcessEdges {
		return fmt.Errorf("invalid process: the %s pane has %d edges; the limit is %d", name, len(pane.Edges), convention.MaxProcessEdges)
	}
	known := map[string]bool{}
	for _, n := range pane.Nodes {
		if !idRe.MatchString(n.ID) {
			return fmt.Errorf("invalid process: step id %q in the %s pane does not match %s", n.ID, name, idRe)
		}
		if known[n.ID] {
			return fmt.Errorf("invalid process: id %q appears twice", n.ID)
		}
		known[n.ID] = true
		switch n.Kind {
		case "", KindStep, KindStart, KindDecision, KindEnd:
		default:
			return fmt.Errorf("invalid process: step %s has kind %q (step, start, decision or end)", n.ID, n.Kind)
		}
		if n.Status != "" && !contains(statuses, n.Status) {
			return fmt.Errorf("invalid process: step %s in the %s pane has status %q (%s)", n.ID, name, n.Status, strings.Join(statuses, ", "))
		}
		if err := checkLabel(n.ID, n.Label, convention.MaxLabel); err != nil {
			return err
		}
	}
	for _, e := range pane.Edges {
		if !known[e.From] || !known[e.To] {
			return fmt.Errorf("invalid process: edge %s -> %s names a step that is not in the %s pane", e.From, e.To, name)
		}
		if e.From == e.To {
			return fmt.Errorf("invalid process: edge %s -> %s joins a step to itself", e.From, e.To)
		}
		if e.Label != "" {
			if err := checkLabel(e.From+" -> "+e.To, e.Label, maxEdgeLabel); err != nil {
				return err
			}
		}
	}
	return nil
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func checkLabel(what, label string, max int) error {
	if strings.TrimSpace(label) == "" {
		return fmt.Errorf("invalid process: %s has an empty label", what)
	}
	if strings.ContainsAny(label, badLabelChars) || strings.ContainsFunc(label, func(r rune) bool { return r < 0x20 }) {
		return fmt.Errorf("invalid process: label %q of %s holds a character that is not allowed (parentheses, < >, quotes, #, backslash, backtick or a control character)", label, what)
	}
	if n := utf8.RuneCountInString(label); n > max {
		return fmt.Errorf("invalid process: label %q of %s is %d characters; the limit is %d. Put the detail in the table row", label, what, n, max)
	}
	return nil
}

// EdgeStatus is how an edge is drawn: a call that touches an added step is new, one that
// touches a removed step is removed, any other is existing.
func (pane Pane) EdgeStatus(e PEdge) string {
	status := map[string]string{}
	for _, n := range pane.Nodes {
		status[n.ID] = n.Status
	}
	if status[e.From] == "removed" || status[e.To] == "removed" {
		return "removed"
	}
	if status[e.From] == "added" || status[e.To] == "added" {
		return "new"
	}
	return "existing"
}

func (n PNode) shape() string {
	l := strings.ReplaceAll(n.Label, `"`, `'`)
	switch n.Kind {
	case KindStart, KindEnd:
		return fmt.Sprintf(`%s(["%s"]):::%s`, n.ID, l, n.Status)
	case KindDecision:
		return fmt.Sprintf(`%s{"%s"}:::%s`, n.ID, l, n.Status)
	}
	return fmt.Sprintf(`%s["%s"]:::%s`, n.ID, l, n.Status)
}

// RenderProcess returns the complete chart source (no code fence, no trailing newline).
func RenderProcess(p Process, th theme.Theme) (string, error) {
	p = p.normalized()
	if err := p.Validate(); err != nil {
		return "", err
	}
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	w("%s", th.InitLine())
	w("graph LR")
	for _, side := range []struct {
		id, title string
		pane      Pane
	}{{"BEFORE", "Before", p.Before}, {"AFTER", "After", p.After}} {
		w(`  subgraph %s["%s"]`, side.id, side.title)
		w("    direction TB")
		for _, n := range side.pane.Nodes {
			w("    %s", n.shape())
		}
		w("  end")
	}
	var kinds []string
	for _, pane := range []Pane{p.Before, p.After} {
		for _, e := range pane.Edges {
			status := pane.EdgeStatus(e)
			arrow := Arrow(status)
			if e.Label != "" {
				arrow += "|" + e.Label + "|"
			}
			w("  %s %s %s", e.From, arrow, e.To)
			kinds = append(kinds, kindOf(status))
		}
	}
	w("  BEFORE ~~~ AFTER")
	for _, l := range th.DefsFor(kinds, "BEFORE,AFTER") {
		w("%s", l)
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// ProcessLegend is the Legend line under the chart.
func ProcessLegend(p Process) string {
	var classes []string
	for _, pane := range []Pane{p.Before, p.After} {
		for _, n := range pane.Nodes {
			classes = append(classes, n.Status)
		}
	}
	return LegendLine(classes)
}

// ProcessASCIILegend is the Legend line under a plain-text drawing of the process.
func ProcessASCIILegend(p Process) string {
	var classes, edges []string
	for _, pane := range []Pane{p.Before, p.After} {
		for _, n := range pane.Nodes {
			classes = append(classes, n.Status)
		}
		for _, e := range pane.Edges {
			edges = append(edges, pane.EdgeStatus(e))
		}
	}
	return ASCIILegendLine(classes, edges)
}

// --- the hidden comment ---

// ProcessCommentPrefix opens the hidden comment that carries the process.
const ProcessCommentPrefix = "<!-- pr-brief:process "

var kindMark = map[string]string{KindStep: "s", KindStart: "b", KindDecision: "d", KindEnd: "e"}
var markKind = map[string]string{"s": KindStep, "b": KindStart, "d": KindDecision, "e": KindEnd}

// processEscaper is labelEscaper, and it also keeps `,` and `:` out of a label.
var processEscaper = strings.NewReplacer("%", "%25", ";", "%3B", "|", "%7C", "-", "%2D", ">", "%3E", "\n", "%0A", "\r", "%0D", ",", "%2C", ":", "%3A")
var processUnescaper = strings.NewReplacer("%3B", ";", "%7C", "|", "%2D", "-", "%3E", ">", "%0A", "\n", "%0D", "\r", "%2C", ",", "%3A", ":", "%25", "%")

var (
	processCommentRe = regexp.MustCompile(`^<!-- pr-brief:process ([^\n]*?) -->$`)
	stepTokenRe      = regexp.MustCompile(`^([BA]\d+)([sbde])([+~\-.])(.+)$`)
	pedgeTokenRe     = regexp.MustCompile(`^([BA]\d+)>([BA]\d+)(?::(.+))?$`)
)

// ProcessComment is the hidden comment for a process. Four sections, joined by `;`: the steps
// of Before (id, kind letter, status marker, then the label), the edges of Before (from, `>`,
// to, and `:label` for a labelled one), then the same two for After.
//
//	<!-- pr-brief:process B1b.Open|B2s-Route;B1>B2;A1b.Open|A2s+Read;A1>A2 -->
func ProcessComment(p Process) string {
	p = p.normalized()
	pane := func(pn Pane) (string, string) {
		var nodes, edges []string
		for _, n := range pn.Nodes {
			nodes = append(nodes, n.ID+kindMark[n.Kind]+statusMarker[n.Status]+processEscaper.Replace(n.Label))
		}
		for _, e := range pn.Edges {
			s := e.From + ">" + e.To
			if e.Label != "" {
				s += ":" + processEscaper.Replace(e.Label)
			}
			edges = append(edges, s)
		}
		return strings.Join(nodes, "|"), strings.Join(edges, ",")
	}
	bn, be := pane(p.Before)
	an, ae := pane(p.After)
	return ProcessCommentPrefix + strings.Join([]string{bn, be, an, ae}, ";") + " -->"
}

// IsProcessComment reports whether a line is a process comment.
func IsProcessComment(line string) bool { return processCommentRe.MatchString(strings.TrimSpace(line)) }

// ParseProcessComment reads a process back out of its comment and validates it.
func ParseProcessComment(line string) (Process, error) {
	m := processCommentRe.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return Process{}, errors.New("not a process comment")
	}
	parts := strings.Split(m[1], ";")
	if len(parts) != 4 {
		return Process{}, fmt.Errorf("a process comment has 4 sections (before steps;before edges;after steps;after edges), found %d", len(parts))
	}
	p := Process{Version: 1}
	for i, pane := range []*Pane{&p.Before, &p.After} {
		if parts[2*i] != "" {
			for _, tok := range strings.Split(parts[2*i], "|") {
				t := stepTokenRe.FindStringSubmatch(tok)
				if t == nil {
					return Process{}, fmt.Errorf("step %q must look like B1s~Label", tok)
				}
				pane.Nodes = append(pane.Nodes, PNode{ID: t[1], Kind: markKind[t[2]], Status: markerStatus[t[3]], Label: processUnescaper.Replace(t[4])})
			}
		}
		if parts[2*i+1] != "" {
			for _, tok := range strings.Split(parts[2*i+1], ",") {
				t := pedgeTokenRe.FindStringSubmatch(tok)
				if t == nil {
					return Process{}, fmt.Errorf("edge %q must look like B1>B2 or B1>B2:yes", tok)
				}
				pane.Edges = append(pane.Edges, PEdge{From: t[1], To: t[2], Label: processUnescaper.Replace(t[3])})
			}
		}
	}
	if err := p.Validate(); err != nil {
		return Process{}, err
	}
	return p, nil
}

// --- plain text ---

// processBoxTexts is the text inside the box of each step, Before first.
func processBoxTexts(p Process) []string {
	var out []string
	for _, pane := range []Pane{p.Before, p.After} {
		for _, n := range pane.Nodes {
			out = append(out, statusMarker[n.Status]+" "+n.Label)
		}
	}
	return out
}

// ProcessCellProblems compares the boxes of a drawing with the boxes the process needs.
func ProcessCellProblems(p Process, cells []string) []string {
	return cellDiff(processBoxTexts(p), cells, "process")
}

// ProcessSpec is what the model needs to draw the process: the text of every box and every call.
func ProcessSpec(p Process) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Draw this process as two stacked parts in one `text` fence, at most %d characters wide: a line `Before`, its boxes, a blank line, a line `After`, its boxes.\n\n", convention.MaxASCIIWidth)
	for _, side := range []struct {
		title string
		pane  Pane
	}{{"Before", p.Before}, {"After", p.After}} {
		fmt.Fprintf(&b, "%s. Boxes. Write each one, with exactly this text inside, on its own line between two `|`:\n", side.title)
		name := map[string]string{}
		for _, n := range side.pane.Nodes {
			name[n.ID] = n.Label
			note := "corners +"
			switch {
			case n.Kind == KindStart || n.Kind == KindEnd:
				note = "start or end: rounded corners (. and ')"
			case n.Kind == KindDecision:
				note = "decision: corners <  >, or a box marked with ?"
			case n.Status == "removed":
				note = "removed: dashed border (- - -)"
			}
			fmt.Fprintf(&b, "  %-34s %s\n", statusMarker[n.Status]+" "+n.Label, note)
		}
		fmt.Fprintf(&b, "%s. Steps run top to bottom. Draw an arrow for each, from the first box to the second:\n", side.title)
		for _, e := range side.pane.Edges {
			style := map[string]string{"new": "new: a double line (= and #)", "existing": "existing: a single line (- and |)", "removed": "removed: a dotted line (. and :)"}[side.pane.EdgeStatus(e)]
			ans := ""
			if e.Label != "" {
				ans = ", answer `" + e.Label + "` written beside the arrow, never between two |"
			}
			fmt.Fprintf(&b, "  %s -> %s   %s%s\n", name[e.From], name[e.To], style, ans)
		}
		b.WriteString("\n")
	}
	b.WriteString("Arrowheads: v, or V for a new call. Put nothing else in a box and no other box in the drawing. Keep the Legend line below the fence as printed.\n")
	return b.String()
}
