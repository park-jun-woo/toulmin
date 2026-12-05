//ff:type feature=approve type=model
//ff:what Funcs — the approve package's TANGL-callable functions (rules)
package approve

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
// The rules read fixed context keys and typed specs, so Usage is empty.
var Funcs = toulmin.Registry{
	"HasApprovalRole": {Fn: HasApprovalRole, Usage: ""},
	"IsAboveLevel":    {Fn: IsAboveLevel, Usage: ""},
	"IsBudgetFrozen":  {Fn: IsBudgetFrozen, Usage: ""},
	"IsCEOOverride":   {Fn: IsCEOOverride, Usage: ""},
	"IsDirectManager": {Fn: IsDirectManager, Usage: ""},
	"IsSmallAmount":   {Fn: IsSmallAmount, Usage: ""},
	"IsUnderBudget":   {Fn: IsUnderBudget, Usage: ""},
	"IsUrgent":        {Fn: IsUrgent, Usage: ""},
}
