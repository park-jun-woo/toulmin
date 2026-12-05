//ff:func feature=policy type=util control=sequence
//ff:what scalarArg — 필수 입력을 문자열·json.Number·정수·실수로 읽어 비교 형태로 (nil 은 "", 다른 타입은 오류)
package policy

import (
	"fmt"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// scalarArg reads the required input name and returns its scalarForm, so an
// ID compares by value whatever its Go type (int64 5 = "5" = json.Number
// "5"). A nil value gives "" — callers treat "" as never equal. A missing
// input, or a value that is not a string or number, is an error.
func scalarArg(ctx toulmin.Context, specs toulmin.Specs, name string) (string, error) {
	v, err := toulmin.Arg[any](ctx, specs, name)
	if err != nil || v == nil {
		return "", err
	}
	s, ok := scalarForm(v)
	if !ok {
		return "", fmt.Errorf("policy: input %q: want string or number, got %T", name, v)
	}
	return s, nil
}
