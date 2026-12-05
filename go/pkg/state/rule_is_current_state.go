//ff:func feature=state type=rule control=sequence
//ff:what IsCurrentState: current-state 가 전이 요청의 from 과 같으면 +1
package state

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// IsCurrentState is a rule: +1 when current-state equals from (the
// transition request's source state), -1 otherwise. Both inputs are
// required: a missing or mistyped input gives -1 with the input error as
// evidence.
func IsCurrentState(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	from, err := toulmin.Arg[string](ctx, specs, "from")
	if err != nil {
		return -1, err
	}
	current, err := toulmin.Arg[string](ctx, specs, "current-state")
	if err != nil {
		return -1, err
	}
	if current != from {
		return -1, nil
	}
	return 1, nil
}
