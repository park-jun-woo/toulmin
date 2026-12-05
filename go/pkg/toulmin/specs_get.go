//ff:func feature=engine type=util control=iteration dimension=1
//ff:what Specs.Get — reads a named input: from ctx when it has a path, else its literal with nested CtxRefs resolved
package toulmin

// Get returns the input named name: read from ctx (1–2 steps, see readPath)
// when its InSpec has a Path, otherwise the literal Value with every CtxRef
// inside it resolved against ctx now (see resolveRefs; the stored Value is
// left untouched). ok is false when no InSpec has that name or the ctx path
// is absent.
func (s Specs) Get(ctx Context, name string) (any, bool) {
	for _, sp := range s {
		if in, isIn := sp.(InSpec); isIn && in.Name == name {
			return in.resolve(ctx)
		}
	}
	return nil, false
}
