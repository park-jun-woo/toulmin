//ff:func feature=expression type=rule control=sequence
//ff:what NotEquals — rule: negation of Equals (tangl 같지 않으면): +1, else -1
package expression

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// NotEquals is tangl's not "equals" (같지 않으면): the inverse of Equals, so a
// missing value is +1.
func NotEquals(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	return judge(ctx, specs, "equals", "target", true)
}
