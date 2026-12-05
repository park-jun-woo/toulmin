//ff:func feature=expression type=rule control=sequence
//ff:what IsTrue — rule: value equals true (tangl `x` 이면 = equals true): +1, else -1
package expression

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// IsTrue is tangl's bare boolean condition (`x` 이면), which tangl
// parses as `x` equals "true": +1 when value's "%v" form is exactly "true"
// (bool true or the string "true"), else -1. A missing value is -1.
func IsTrue(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	lhs, err := toulmin.Arg[any](ctx, specs, "value")
	return decide("equals", lhs, err == nil, "true", true, false)
}
