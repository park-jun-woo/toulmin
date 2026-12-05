//ff:func feature=moderate type=util control=selection
//ff:what argNum — reads a required numeric input as float64 (accepts float64, int64 and int)
package moderate

import (
	"fmt"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// argNum reads the input name (see toulmin.Specs.Get) as a float64. TANGL
// numeric literals arrive as int64 while ctx facts may be float64 or int, so
// all three are accepted. A missing input or any other type (nil included) is
// an error.
func argNum(ctx toulmin.Context, specs toulmin.Specs, name string) (float64, error) {
	v, ok := specs.Get(ctx, name)
	if !ok {
		return 0, fmt.Errorf("moderate: missing input %q", name)
	}
	switch n := v.(type) {
	case float64:
		return n, nil
	case int64:
		return float64(n), nil
	case int:
		return float64(n), nil
	default:
		return 0, fmt.Errorf("moderate: input %q: want a number, got %T", name, v)
	}
}
