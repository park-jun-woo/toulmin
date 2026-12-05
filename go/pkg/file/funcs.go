//ff:type feature=file type=model
//ff:what Funcs — the file package's TANGL-callable functions (Upload, Download, Delete)
package file

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
var Funcs = toulmin.Registry{
	"Upload": {Fn: Upload, Usage: `
in:
  key: string
  body: string
out:
  key: string
`},
	"Download": {Fn: Download, Usage: `
in:
  key: string
out:
  body: string
`},
	"Delete": {Fn: Delete, Usage: `
in:
  key: string
`},
}
