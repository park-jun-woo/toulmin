//ff:func feature=auth type=util control=sequence
//ff:what GenerateResetToken — do: 비밀번호 리셋용 32바이트 랜덤 hex 토큰(64자)을 token 으로 낸다
package auth

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// @func generateResetToken
// @description 비밀번호 리셋용 32바이트 랜덤 hex 토큰을 생성한다

// GenerateResetToken is a do: it writes a 64-character hex token made of 32
// random bytes to the output token. crypto/rand.Read never returns an error
// (since Go 1.24 it crashes the program instead), so there is no error path
// besides the output write.
func GenerateResetToken(ctx toulmin.Context, specs toulmin.Specs) error {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return specs.Set(ctx, "token", hex.EncodeToString(b))
}
