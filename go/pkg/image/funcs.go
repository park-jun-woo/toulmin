//ff:type feature=image type=model
//ff:what Funcs — the image package's TANGL-callable functions (Thumbnail, OgImage)
package image

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
var Funcs = toulmin.Registry{
	"Thumbnail": {Fn: Thumbnail, Usage: `
in:
  data: "[]byte"
out:
  data: "[]byte"
`},
	"OgImage": {Fn: OgImage, Usage: `
in:
  data: "[]byte"
out:
  data: "[]byte"
`},
}
