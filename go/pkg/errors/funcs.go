//ff:type feature=errors type=model
//ff:what Funcs — the errors package's TANGL-callable functions (Response)
package errors

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
var Funcs = toulmin.Registry{
	"Response": {Fn: Response, Usage: `
in:
  code: int64
  message: string
`},
}
