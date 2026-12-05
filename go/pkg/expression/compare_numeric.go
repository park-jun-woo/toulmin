//ff:func feature=expression type=util control=sequence
//ff:what compareNumeric — parses both sides' "%v" forms as float64 and applies a numeric operator
package expression

import (
	"fmt"
	"strconv"
)

// compareNumeric mirrors tangl's eval.compareNumeric: lhs and rhs are parsed
// from their "%v" form as float64; if either does not parse, it is false.
func compareNumeric(op string, lhs, rhs any) bool {
	fv, ferr := strconv.ParseFloat(fmt.Sprintf("%v", lhs), 64)
	tv, terr := strconv.ParseFloat(fmt.Sprintf("%v", rhs), 64)
	if ferr != nil || terr != nil {
		return false
	}
	return numericOp(op, fv, tv)
}
