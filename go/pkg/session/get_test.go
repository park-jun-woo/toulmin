//ff:func feature=session type=util control=sequence
//ff:what TestGet — writes the stored value to out value; missing key input and model errors fail; before Init it is an error
package session

import (
	"context"
	"testing"
	"time"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestGet(t *testing.T) {
	m := NewMemorySession()
	Init(m)
	_ = m.Set(context.Background(), "k", "v", time.Minute)
	ctx := toulmin.NewContext()
	key := toulmin.InSpec{Name: "key", Value: "k"}
	out := toulmin.OutSpec{Name: "value", Path: []string{"stored"}}
	if err := Get(ctx, toulmin.Specs{key, out}); err != nil {
		t.Fatal(err)
	}
	if got, _ := ctx.Get("stored"); got != `"v"` {
		t.Fatalf("value = %v", got)
	}
	if err := Get(ctx, toulmin.Specs{out}); err == nil {
		t.Fatal("expected missing key error")
	}
	Init(errModel{})
	if err := Get(ctx, toulmin.Specs{key, out}); err == nil {
		t.Fatal("expected model error")
	}
	Init(nil)
	if err := Get(ctx, toulmin.Specs{key, out}); err == nil {
		t.Fatal("before Init: want error")
	}
}
