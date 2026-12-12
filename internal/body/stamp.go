package body

import (
	"regexp"
	"strings"

	"github.com/gagoar/pr-brief/internal/convention"
)

var toolRe = regexp.MustCompile(`(?m)^<!-- pr-brief:tool v([0-9]+\.[0-9]+\.[0-9]+) -->[ \t]*\n`)

// ToolVersion is the version of pr-brief that wrote the description, from the stamp that
// `assemble` puts as the last line of the block. It is empty when there is no stamp.
func ToolVersion(desc string) string {
	m := FindMarkers(desc)
	if !m.Found {
		return ""
	}
	if s := toolRe.FindStringSubmatch(desc[m.BeginIdx:m.EndIdx]); s != nil {
		return s[1]
	}
	return ""
}

// Stamp records version as the last line of the block, just before the end marker, and replaces an
// older stamp. A body with no block, or a version that is not x.y.z, comes back unchanged.
func Stamp(desc, version string) string {
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(version) {
		return desc
	}
	m := FindMarkers(desc)
	if !m.Found {
		return desc
	}
	block := toolRe.ReplaceAllString(desc[m.BeginIdx:m.EndIdx], "")
	i := strings.LastIndex(block, convention.End)
	block = block[:i] + convention.ToolPrefix + version + " -->\n" + block[i:]
	return desc[:m.BeginIdx] + block + desc[m.EndIdx:]
}
