//ff:func feature=expression type=rule control=sequence
//ff:what IsNotGreaterThan — rule: negation of IsGreaterThan (tangl 보다 크지 않으면): +1, else -1
package expression

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// IsNotGreaterThan is tangl's not "is greater than" (보다 크지 않으면): the inverse
// of IsGreaterThan, so a missing or unparsable side is +1.
func IsNotGreaterThan(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	return judge(ctx, specs, "is greater than", "target", true)
}
