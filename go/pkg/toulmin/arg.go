//ff:func feature=engine type=util control=sequence
//ff:what Arg — reads a required named input as type T (missing or wrong type is an error)
package toulmin

import "fmt"

// Arg reads the input name (see Specs.Get) as T. A missing input or a value
// of another type is an error; a nil value yields T's zero value. Numeric
// literals arrive as int64.
func Arg[T any](ctx Context, specs Specs, name string) (T, error) {
	var zero T
	v, ok := specs.Get(ctx, name)
	if !ok {
		return zero, fmt.Errorf("toulmin: missing input %q", name)
	}
	return castArg[T](name, v)
}
