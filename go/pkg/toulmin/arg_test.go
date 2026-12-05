//ff:func feature=engine type=util control=sequence
//ff:what TestArg — present value, missing input error, wrong type error
package toulmin

import "testing"

func TestArg(t *testing.T) {
	ctx := NewContext()
	specs := Specs{InSpec{Name: "code", Value: int64(403)}}
	if v, err := Arg[int64](ctx, specs, "code"); err != nil || v != 403 {
		t.Fatalf("got %v %v", v, err)
	}
	if _, err := Arg[int64](ctx, specs, "none"); err == nil {
		t.Fatal("want missing error")
	}
	if _, err := Arg[string](ctx, specs, "code"); err == nil {
		t.Fatal("want type error")
	}
}
