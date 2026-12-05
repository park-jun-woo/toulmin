//ff:type feature=queue type=model
//ff:what Funcs — the queue package's TANGL-callable functions (Publish)
package queue

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
var Funcs = toulmin.Registry{
	"Publish": {Fn: Publish, Usage: `
in:
  topic: string
  payload: any
  delay: int64
  priority: string
`},
}
