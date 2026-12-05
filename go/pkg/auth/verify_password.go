//ff:func feature=auth type=rule control=sequence
//ff:what VerifyPassword — rule: 저장된 bcrypt 해시와 평문 비밀번호가 일치하면 +1, 아니면 -1
package auth

import (
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	"golang.org/x/crypto/bcrypt"
)

// @func verifyPassword
// @error 401
// @description 저장된 해시와 평문 비밀번호가 일치하는지 검증한다

// VerifyPassword is a rule: +1 when password matches password-hash, -1
// otherwise. The evidence of a -1 is the cause: the bcrypt error
// (bcrypt.ErrMismatchedHashAndPassword, bcrypt.ErrHashTooShort, ...) or the
// input error. Callers map -1 to 401. Run it against DummyHash when the
// user lookup misses to keep timings symmetric.
func VerifyPassword(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	hash, err := toulmin.Arg[string](ctx, specs, "password-hash")
	if err != nil {
		return -1, err
	}
	password, err := toulmin.Arg[string](ctx, specs, "password")
	if err != nil {
		return -1, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return -1, err
	}
	return 1, nil
}
