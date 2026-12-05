//ff:func feature=session type=util control=sequence
//ff:what Get — do: reads key from the session model and writes it to out value
package session

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// @func get
// @description 세션에서 key로 value를 조회한다
// @error 404

// Get is a do: it reads key from the package model (see Init) and writes the
// stored JSON string to the output value. A missing or expired key yields
// value "" and no error. A missing or mistyped input, or a model failure,
// is returned as an error. (@error 404 is the declared not-found status;
// the bundled memory model reports a missing key as "" rather than an error.)
// Calling it before Init (no model configured) returns an error.
func Get(ctx toulmin.Context, specs toulmin.Specs) error {
	key, err := toulmin.Arg[string](ctx, specs, "key")
	if err != nil {
		return err
	}
	model, err := requireModel()
	if err != nil {
		return err
	}
	value, err := model.Get(toulmin.GoContext(ctx), key)
	if err != nil {
		return err
	}
	return specs.Set(ctx, "value", value)
}
