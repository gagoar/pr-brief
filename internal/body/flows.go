package body

import (
	"fmt"
	"strings"

	"github.com/gagoar/pr-brief/internal/convention"
)

// FlowsFoldSummary is the summary line of the fold that holds the flows.
func FlowsFoldSummary(n int) string {
	return fmt.Sprintf("<summary>Flows (%d): the changed code behind each step</summary>", n)
}

// WrapFlows folds the flows of a description under the Before and after view. The fold is a
// `<details>` element inside the Change map: it opens before the first `### ` heading that is not
// the Before and after view, and it closes before `## Review guide`. It returns the text
// unchanged, and false, when there is no flow, or when the Change map already holds a fold.
// text may be a whole description: only the Change map is read, and only outside code fences.
func WrapFlows(text string) (string, bool) {
	lines := strings.Split(text, "\n")
	var fs fenceFlag
	mapAt, guideAt, first, flows := -1, -1, -1, 0
	folded := false
	for i, l := range lines {
		fs.next(l)
		if fs.in {
			continue
		}
		t := strings.TrimSpace(l)
		switch {
		case mapAt < 0 && l == convention.Sections[1]:
			mapAt = i
		case mapAt >= 0 && guideAt < 0 && l == convention.Sections[2]:
			guideAt = i
		case mapAt >= 0 && guideAt < 0 && strings.HasPrefix(l, "### ") && t != convention.ProcessHeading:
			if first < 0 {
				first = i
			}
			flows++
		case mapAt >= 0 && guideAt < 0 && strings.HasPrefix(t, "<details"):
			folded = true
		}
	}
	if mapAt < 0 || guideAt < 0 || first < 0 || folded {
		return text, false
	}
	end := guideAt
	for end > first && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	var out []string
	out = append(out, lines[:first]...)
	out = append(out, "<details>", FlowsFoldSummary(flows), "")
	out = append(out, lines[first:end]...)
	out = append(out, "", "</details>", "")
	out = append(out, lines[guideAt:]...)
	return strings.Join(out, "\n"), true
}
