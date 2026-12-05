//ff:type feature=config type=model
//ff:what Funcs — the config package has no TANGL-callable functions (env helpers stay Go API)
package config

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs is empty: Get and MustGet read process environment variables for
// hand-written boot code. Infrastructure settings are not workflow inputs,
// so they are not exposed to TANGL documents.
var Funcs = toulmin.Registry{}
