//ff:type feature=engine type=model
//ff:what FuncEntry — one registered function and its YAML usage (in/out names and Go types)
package toulmin

// FuncEntry is one Registry entry. Fn is a rule
// (func(Context, Specs) (float64, any), or the bool form) or a do
// (func(Context, Specs) error). Usage is YAML with optional `in:` and `out:`
// maps from a kebab-case name to a Go type name (rules have no `out:`).
type FuncEntry struct {
	Fn    any
	Usage string
}
