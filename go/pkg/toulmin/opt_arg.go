//ff:func feature=engine type=util control=sequence
//ff:what OptArg — reads an optional named input as type T (missing → zero value)
package toulmin

// OptArg is Arg for optional inputs: a missing input yields T's zero value
// and no error; a value of another type is still an error.
func OptArg[T any](ctx Context, specs Specs, name string) (T, error) {
	v, ok := specs.Get(ctx, name)
	if !ok {
		var zero T
		return zero, nil
	}
	return castArg[T](name, v)
}
