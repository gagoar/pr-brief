package gate

import (
	"regexp"
	"strconv"
)

var semverRe = regexp.MustCompile(`^v?([0-9]+)\.([0-9]+)\.([0-9]+)(-.*)?$`)

// versionLess reports whether release version a is older than release version b. A version that is
// empty, a dev build (a suffix such as -dev) or not x.y.z is never older: such a gate keeps every finding.
func versionLess(a, b string) bool {
	ma, mb := semverRe.FindStringSubmatch(a), semverRe.FindStringSubmatch(b)
	if ma == nil || mb == nil || ma[4] != "" {
		return false
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(ma[i])
		y, _ := strconv.Atoi(mb[i])
		if x != y {
			return x < y
		}
	}
	return false
}
