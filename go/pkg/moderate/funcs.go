//ff:type feature=moderate type=model
//ff:what Funcs — the moderate package's TANGL-callable rules (IsVerifiedUser, ContainsSpam, ...)
package moderate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
// The rules read fixed ctx keys and typed Specs, not InSpec inputs, so Usage is empty.
var Funcs = toulmin.Registry{
	"IsVerifiedUser":     {Fn: IsVerifiedUser, Usage: ""},
	"IsTrustedUser":      {Fn: IsTrustedUser, Usage: ""},
	"ContainsHateSpeech": {Fn: ContainsHateSpeech, Usage: ""},
	"ContainsSpam":       {Fn: ContainsSpam, Usage: ""},
	"ContainsNSFW":       {Fn: ContainsNSFW, Usage: ""},
	"IsNewsContext":      {Fn: IsNewsContext, Usage: ""},
	"IsEducational":      {Fn: IsEducational, Usage: ""},
	"IsAdultChannel":     {Fn: IsAdultChannel, Usage: ""},
	"HasMinPosts":        {Fn: HasMinPosts, Usage: ""},
}
