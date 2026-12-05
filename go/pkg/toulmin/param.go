//ff:type feature=engine type=model
//ff:what Param — one usage parameter: kebab-case name and Go type name
package toulmin

// Param is one `in:` or `out:` entry of a Usage.
type Param struct {
	Name string
	Type string
}
