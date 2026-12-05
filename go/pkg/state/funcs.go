//ff:type feature=state type=model
//ff:what Funcs — the state package's TANGL-callable functions (rules)
package state

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
// The criterion input expires-at is also accepted as the typed Spec
// ExpirySpec (see IsExpired).
var Funcs = toulmin.Registry{
	"IsCurrentState": {Fn: IsCurrentState, Usage: `
in:
  from: string
  current-state: string
`},
	"IsExpired": {Fn: IsExpired, Usage: `
in:
  expires-at: time.Time
`},
	"IsOwner": {Fn: IsOwner, Usage: `
in:
  user-id: string
  resource-owner-id: string
`},
}
