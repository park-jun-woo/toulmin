//ff:func feature=engine type=util control=sequence
//ff:what TestInSpecResolve — path read (present/absent) and literal with resolved refs
package toulmin

import "testing"

func TestInSpecResolve(t *testing.T) {
	ctx := NewContext()
	ctx.Set("k", "v")
	if v, ok := (InSpec{Name: "a", Path: []string{"k"}}).resolve(ctx); !ok || v != "v" {
		t.Fatal("path")
	}
	if _, ok := (InSpec{Name: "a", Path: []string{"none"}}).resolve(ctx); ok {
		t.Fatal("absent path")
	}
	if v, ok := (InSpec{Name: "a", Value: []any{CtxRef{Path: []string{"k"}}}}).resolve(ctx); !ok || v.([]any)[0] != "v" {
		t.Fatal("literal with ref")
	}
}
