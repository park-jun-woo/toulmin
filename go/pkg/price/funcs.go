//ff:type feature=price type=model
//ff:what Funcs — price 패키지의 TANGL 호출 함수 (할인 rule)
package price

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
// discount is also taken from a typed *DiscountSpec, level and discount from
// a typed *MemberSpec, min-quantity from a typed *BulkOrderSpec, when one is
// attached.
var Funcs = toulmin.Registry{
	"HasCoupon": {Fn: HasCoupon, Usage: `
in:
  base-price: float64
  coupons: "[]Coupon"
  discount: "*DiscountSpec"
`},
	"IsMemberLevel": {Fn: IsMemberLevel, Usage: `
in:
  membership: string
  level: string
  discount: "*DiscountSpec"
`},
	"HasActivePromotion": {Fn: HasActivePromotion, Usage: `
in:
  promotions: "[]Promotion"
  discount: "*DiscountSpec"
`},
	"IsAlreadyDiscounted": {Fn: IsAlreadyDiscounted, Usage: `
in:
  request-metadata: map[string]any
`},
	"IsBulkOrder": {Fn: IsBulkOrder, Usage: `
in:
  quantity: int64
  min-quantity: int64
`},
}
