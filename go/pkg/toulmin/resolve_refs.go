//ff:func feature=engine type=util control=selection
//ff:what resolveRefs — replaces every CtxRef inside v with its current ctx value, copying only what changes
package toulmin

// resolveRefs returns v with each CtxRef (at the top, or nested in
// map[string]any and []any) replaced by its value in ctx (nil when absent).
// Maps and slices that contain a reference are copied; v itself is never
// modified, and changed reports whether anything was replaced.
func resolveRefs(ctx Context, v any) (out any, changed bool) {
	switch x := v.(type) {
	case CtxRef:
		r, _ := readRef(ctx, x.Path)
		return r, true
	case map[string]any:
		return resolveMap(ctx, x)
	case []any:
		return resolveSlice(ctx, x)
	default:
		return v, false
	}
}
