//ff:func feature=engine type=util control=sequence
//ff:what TestOptArg — missing input gives zero value; present value cast
package toulmin

import "testing"

func TestOptArg(t *testing.T) {
	ctx := NewContext()
	specs := Specs{InSpec{Name: "ttl", Value: int64(60)}}
	if v, err := OptArg[int64](ctx, specs, "none"); err != nil || v != 0 {
		t.Fatalf("missing: %v %v", v, err)
	}
	if v, err := OptArg[int64](ctx, specs, "ttl"); err != nil || v != 60 {
		t.Fatalf("present: %v %v", v, err)
	}
}
