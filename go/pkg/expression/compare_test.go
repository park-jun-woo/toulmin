//ff:func feature=expression type=util control=sequence
//ff:what TestCompare — an operator outside tangl's eight is false, as in tangl's compareVals
package expression

import "testing"

func TestCompare(t *testing.T) {
	if compare("is between", int64(1), true, int64(1)) {
		t.Fatal("unknown operator must be false")
	}
}
