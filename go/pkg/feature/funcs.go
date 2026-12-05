//ff:type feature=feature type=model
//ff:what Funcs — the feature package's TANGL-callable rules (IsBetaUser, IsRegion, ...)
package feature

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
// The rules read fixed ctx keys and typed Specs, not InSpec inputs, so Usage is empty.
var Funcs = toulmin.Registry{
	"IsBetaUser":         {Fn: IsBetaUser, Usage: ""},
	"IsInternalStaff":    {Fn: IsInternalStaff, Usage: ""},
	"IsRegion":           {Fn: IsRegion, Usage: ""},
	"HasAttribute":       {Fn: HasAttribute, Usage: ""},
	"IsLegacyBrowser":    {Fn: IsLegacyBrowser, Usage: ""},
	"IsUserInPercentage": {Fn: IsUserInPercentage, Usage: ""},
}
