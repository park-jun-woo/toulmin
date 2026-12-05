//ff:type feature=state type=model
//ff:what Funcs — the state package's TANGL-callable functions (rules)
package state

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
// The rules read fixed context keys and typed specs, so Usage is empty.
var Funcs = toulmin.Registry{
	"IsCurrentState": {Fn: IsCurrentState, Usage: ""},
	"IsExpired":      {Fn: IsExpired, Usage: ""},
	"IsOwner":        {Fn: IsOwner, Usage: ""},
}
