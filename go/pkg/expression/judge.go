//ff:func feature=expression type=util control=sequence
//ff:what judge — reads value (and the named right side) and decides a tangl comparison
package expression

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// judge reads the left side "value" with toulmin.Arg — a missing input is
// tangl's no-value (ok=false) — and, when rhsName is set, the right side with
// toulmin.OptArg: tangl ignores whether the right side resolved, so a missing
// one is nil. Inputs are read as any, so no value is a type error; like tangl
// the comparison works on the "%v" forms.
func judge(ctx toulmin.Context, specs toulmin.Specs, op, rhsName string, negate bool) (float64, any) {
	lhs, err := toulmin.Arg[any](ctx, specs, "value")
	ok := err == nil
	var rhs any
	if rhsName != "" {
		rhs, _ = toulmin.OptArg[any](ctx, specs, rhsName)
	}
	return decide(op, lhs, ok, rhs, rhsName != "", negate)
}
