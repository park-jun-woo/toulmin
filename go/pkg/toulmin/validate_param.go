//ff:func feature=engine type=validator control=sequence
//ff:what validateParam — checks a param name is kebab-case and its type is a Go type expression
package toulmin

import (
	"fmt"
	"go/parser"
)

// validateParam rejects names that are not lowercase kebab-case and types
// that do not parse as a Go type expression.
func validateParam(p Param) error {
	if !kebabPattern.MatchString(p.Name) {
		return fmt.Errorf("name must be lowercase kebab-case")
	}
	expr, err := parser.ParseExpr(p.Type)
	if err != nil || !isTypeExpr(expr) {
		return fmt.Errorf("type %q is not a Go type", p.Type)
	}
	return nil
}
