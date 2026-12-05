//ff:func feature=approve type=util control=selection
//ff:what numArg — 필수 수 입력을 float64로 읽는다 (float64·int64·int 허용)
package approve

import (
	"fmt"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// numArg reads the required input name as a number. TANGL numeric literals
// arrive as int64; Go callers and the Flow context pass float64 (amount) or
// int (approver level). Anything else, nil included, is an error.
func numArg(ctx toulmin.Context, specs toulmin.Specs, name string) (float64, error) {
	v, err := toulmin.Arg[any](ctx, specs, name)
	if err != nil {
		return 0, err
	}
	switch n := v.(type) {
	case float64:
		return n, nil
	case int64:
		return float64(n), nil
	case int:
		return float64(n), nil
	default:
		return 0, fmt.Errorf("approve: input %q: want a number, got %T", name, v)
	}
}
