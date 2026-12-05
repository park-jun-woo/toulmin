//ff:func feature=auth type=util control=sequence
//ff:what VerifyToken — do: HS256 JWT 를 검증하고 claim 집합을 claims 로 낸다 (실패 시 멈춤)
package auth

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// VerifyToken is a do: it verifies the input token as an HS256-signed,
// unexpired JWT and writes its claim set to claims as map[string]any. JSON
// numbers come out as int64 when they are integers (IDs beyond 2^53 stay
// exact) and float64 otherwise. Only HS256 is accepted; any other alg, a bad
// signature, an expired token, or a missing secret is an error, which stops
// the workflow (callers map it to 401).
func VerifyToken(ctx toulmin.Context, specs toulmin.Specs) error {
	token, err := toulmin.Arg[string](ctx, specs, "token")
	if err != nil {
		return err
	}
	claims, err := parseToken(token)
	if err != nil {
		return err
	}
	return specs.Set(ctx, "claims", plainNumbers(map[string]any(claims)))
}
