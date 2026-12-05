//ff:func feature=engine type=util control=sequence
//ff:what InSpec.resolve — the input's current value: its ctx path read, or its literal with CtxRefs resolved
package toulmin

// resolve returns the value this input has in ctx now; ok is false when its
// Path is absent.
func (s InSpec) resolve(ctx Context) (any, bool) {
	if len(s.Path) > 0 {
		return readPath(ctx, s.Path)
	}
	v, _ := resolveRefs(ctx, s.Value)
	return v, true
}
