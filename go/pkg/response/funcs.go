//ff:type feature=response type=model
//ff:what Funcs — the response package's TANGL-callable functions (JSON)
package response

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package. JSON
// takes any input names (the `in:` wildcard): they are the response fields.
var Funcs = toulmin.Registry{
	"JSON": {Fn: JSON, Usage: `
in:
  "*": any
`},
}
