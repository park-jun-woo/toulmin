//ff:func feature=expression type=util control=sequence
//ff:what isMember — "is in" membership of lhs in a string-list Spec (exact) or a comma-list rhs
package expression

import "fmt"

// isMember mirrors tangl's eval.isInVals: a missing lhs is never a member; an
// rhs
// exposing StringList() (toulmin.StringListSpec) is matched exactly against
// the lhs "%v" form; any other rhs is a comma-separated list in its "%v" form.
func isMember(lhs any, ok bool, rhs any) bool {
	if !ok {
		return false
	}
	if list, yes := rhs.(interface{ StringList() []string }); yes {
		return containsString(list.StringList(), fmt.Sprintf("%v", lhs))
	}
	return inCommaList(fmt.Sprintf("%v", lhs), fmt.Sprintf("%v", rhs))
}
