//ff:func feature=response type=util control=sequence
//ff:what TestJSON — 모든 입력을 본문 map 으로 맥락["response"] 에 두고, 출력은 무시, 없는 맥락은 nil
package response

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestJSON(t *testing.T) {
	ctx := toulmin.NewContext()
	ctx.Set("user", map[string]any{"id": int64(7), "email": "a@b.c"})
	specs := toulmin.Specs{
		toulmin.InSpec{Name: "user", Path: []string{"user"}},
		toulmin.InSpec{Name: "id", Path: []string{"user", "id"}},
		toulmin.InSpec{Name: "access_token", Value: "tok"},
		toulmin.InSpec{Name: "total", Value: int64(3)},
		toulmin.InSpec{Name: "missing", Path: []string{"nope"}},
		toulmin.OutSpec{Name: "x", Path: []string{"x"}},
	}
	if err := JSON(ctx, specs); err != nil {
		t.Fatal(err)
	}
	got, _ := ctx.Get("response")
	want := map[string]any{
		"user":         map[string]any{"id": int64(7), "email": "a@b.c"},
		"id":           int64(7),
		"access_token": "tok",
		"total":        int64(3),
		"missing":      nil,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
	if _, ok := ctx.Get("x"); ok {
		t.Fatal("outputs must be ignored")
	}
	if err := JSON(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := ctx.Get("response"); !reflect.DeepEqual(got, map[string]any{}) {
		t.Fatalf("empty: got %#v", got)
	}
}
