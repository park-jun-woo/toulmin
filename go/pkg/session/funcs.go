//ff:type feature=session type=model
//ff:what Funcs — the session package's TANGL-callable functions (Set, Get, Delete)
package session

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
var Funcs = toulmin.Registry{
	"Set": {Fn: Set, Usage: `
in:
  key: string
  value: string
  ttl: int64
`},
	"Get": {Fn: Get, Usage: `
in:
  key: string
out:
  value: string
`},
	"Delete": {Fn: Delete, Usage: `
in:
  key: string
`},
}
