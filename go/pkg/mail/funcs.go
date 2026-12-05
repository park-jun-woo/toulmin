//ff:type feature=mail type=model
//ff:what Funcs — the mail package's TANGL-callable functions (SendEmail, SendTemplateEmail)
package mail

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
var Funcs = toulmin.Registry{
	"SendEmail": {Fn: SendEmail, Usage: `
in:
  host: string
  port: int64
  username: string
  password: string
  from: string
  to: string
  subject: string
  body: string
`},
	"SendTemplateEmail": {Fn: SendTemplateEmail, Usage: `
in:
  to: string
  subject: string
  template-name: string
  data: any
`},
}
