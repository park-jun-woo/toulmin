//ff:func feature=engine type=util control=sequence
//ff:what TestResolveRefs — top-level ref, absent ref → nil, nested map/slice refs, and ref-free values unchanged
package toulmin

import (
	"reflect"
	"testing"
)

func TestResolveRefs(t *testing.T) {
	ctx := NewContext()
	ctx.Set("user", map[string]any{"id": int64(7)})
	if v, changed := resolveRefs(ctx, CtxRef{Path: []string{"user", "id"}}); !changed || v != int64(7) {
		t.Fatalf("top ref: %v %v", v, changed)
	}
	if v, changed := resolveRefs(ctx, CtxRef{Path: []string{"none"}}); !changed || v != nil {
		t.Fatalf("absent ref: %v %v", v, changed)
	}
	in := map[string]any{"opts": map[string]any{"user-id": CtxRef{Path: []string{"user", "id"}}}, "list": []any{1, CtxRef{Path: []string{"user", "id"}}}}
	v, changed := resolveRefs(ctx, in)
	want := map[string]any{"opts": map[string]any{"user-id": int64(7)}, "list": []any{1, int64(7)}}
	if !changed || !reflect.DeepEqual(v, want) {
		t.Fatalf("nested: %#v", v)
	}
	if _, isRef := in["opts"].(map[string]any)["user-id"].(CtxRef); !isRef {
		t.Fatal("original value modified")
	}
	if v, changed := resolveRefs(ctx, "money"); changed || v != "money" {
		t.Fatal("plain value")
	}
}
