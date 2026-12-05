//ff:type feature=price type=model
//ff:what Funcs — the price package's TANGL-callable rules (HasCoupon, IsMemberLevel, ...)
package price

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
// The rules read fixed ctx keys and typed Specs, not InSpec inputs, so Usage is empty.
var Funcs = toulmin.Registry{
	"HasCoupon":           {Fn: HasCoupon, Usage: ""},
	"IsMemberLevel":       {Fn: IsMemberLevel, Usage: ""},
	"HasActivePromotion":  {Fn: HasActivePromotion, Usage: ""},
	"IsAlreadyDiscounted": {Fn: IsAlreadyDiscounted, Usage: ""},
	"IsBulkOrder":         {Fn: IsBulkOrder, Usage: ""},
}
