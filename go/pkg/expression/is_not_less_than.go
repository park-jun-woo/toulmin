//ff:func feature=expression type=rule control=sequence
//ff:what IsNotLessThan — rule: negation of IsLessThan (tangl 보다 작지 않으면): +1, else -1
package expression

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// IsNotLessThan is tangl's not "is less than" (보다 작지 않으면): the inverse of
// IsLessThan, so a missing or unparsable side is +1.
func IsNotLessThan(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	return judge(ctx, specs, "is less than", "target", true)
}
