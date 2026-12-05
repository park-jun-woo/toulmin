//ff:func feature=engine type=util control=iteration dimension=1
//ff:what resolvedSpecs — specs with each InSpec's ctx path or nested CtxRefs replaced by current values (memo key)
package toulmin

// resolvedSpecs returns specs as the rule will see them now: each InSpec
// with a Path whose value is present becomes a literal InSpec of that value,
// and each literal has its CtxRefs resolved. An absent path is kept as is.
// Other Specs are unchanged. The rule result memo compares these, so two
// calls whose inputs resolve to equal values are the same computation.
func resolvedSpecs(ctx Context, specs Specs) Specs {
	out := make(Specs, len(specs))
	for i, sp := range specs {
		out[i] = sp
		in, isIn := sp.(InSpec)
		if !isIn {
			continue
		}
		if v, ok := in.resolve(ctx); ok {
			out[i] = InSpec{Name: in.Name, Value: v}
		}
	}
	return out
}
