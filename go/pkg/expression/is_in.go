//ff:func feature=expression type=rule control=sequence
//ff:what IsIn — rule: value is a member of list (tangl 중 하나면): +1, else -1
package expression

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// IsIn is tangl's "is in": +1 when value is present and its "%v" form is an
// item of list — exactly, when list is a toulmin.StringListSpec (anything with
// StringList()); otherwise one of the comma-separated, space-trimmed items of
// list's "%v" form. A missing value is -1.
func IsIn(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	return judge(ctx, specs, "is in", "list", false)
}
