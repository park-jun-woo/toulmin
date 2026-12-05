//ff:func feature=expression type=rule control=sequence
//ff:what IsNotAtLeast — rule: negation of IsAtLeast (tangl 이상이 아니면): +1, else -1
package expression

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// IsNotAtLeast is tangl's not "is at least" (이상이 아니면): the inverse of
// IsAtLeast, so a missing or unparsable side is +1.
func IsNotAtLeast(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	return judge(ctx, specs, "is at least", "target", true)
}
