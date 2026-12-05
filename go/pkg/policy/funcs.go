//ff:type feature=policy type=model
//ff:what Funcs — the policy package's TANGL-callable functions (rules)
package policy

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
// Criteria inputs header, role and list are also accepted as the typed Specs
// HeaderSpec, RoleSpec and IPListSpec (see each rule's doc).
var Funcs = toulmin.Registry{
	"HasHeader": {Fn: HasHeader, Usage: `
in:
  header: string
  headers: map[string]string
`},
	"IsAuthenticated": {Fn: IsAuthenticated, Usage: `
in:
  user: any
`},
	"IsIPInList": {Fn: IsIPInList, Usage: `
in:
  list: "[]string"
  client-ip: string
`},
	"IsInRole": {Fn: IsInRole, Usage: `
in:
  user: any
  user-role: string
  role: string
`},
	"IsOwner": {Fn: IsOwner, Usage: `
in:
  user: any
  user-id: string
  resource-owner: string
`},
	"IsRateLimited": {Fn: IsRateLimited, Usage: `
in:
  rate-limiter: RateLimiter
  client-ip: string
`},
}
