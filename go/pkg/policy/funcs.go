//ff:type feature=policy type=model
//ff:what Funcs — the policy package's TANGL-callable functions (rules)
package policy

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
// The rules read fixed context keys and typed specs, so Usage is empty.
var Funcs = toulmin.Registry{
	"HasHeader":       {Fn: HasHeader, Usage: ""},
	"IsAuthenticated": {Fn: IsAuthenticated, Usage: ""},
	"IsIPInList":      {Fn: IsIPInList, Usage: ""},
	"IsInRole":        {Fn: IsInRole, Usage: ""},
	"IsOwner":         {Fn: IsOwner, Usage: ""},
	"IsRateLimited":   {Fn: IsRateLimited, Usage: ""},
}
