//ff:func feature=expression type=util control=iteration dimension=1
//ff:what inCommaList — reports whether lhs equals any comma-separated, space-trimmed item of rhs
package expression

import "strings"

// inCommaList mirrors tangl's eval.compareIn: lhs is a member when it equals
// one of rhs's comma-separated items after trimming spaces.
func inCommaList(lhs, rhs string) bool {
	for _, item := range strings.Split(rhs, ",") {
		if strings.TrimSpace(item) == lhs {
			return true
		}
	}
	return false
}
