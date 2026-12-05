//ff:type feature=auth type=model
//ff:what Funcs — auth 패키지의 TANGL 호출 함수 (비밀번호·리셋 토큰·JWT 발급/검증·refresh 회전·로그아웃)
package auth

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGL documents may call from this package.
var Funcs = toulmin.Registry{
	"HashPassword": {Fn: HashPassword, Usage: `
in:
  password: string
out:
  hashed-password: string
`},
	"VerifyPassword": {Fn: VerifyPassword, Usage: `
in:
  password-hash: string
  password: string
`},
	"GenerateResetToken": {Fn: GenerateResetToken, Usage: `
out:
  token: string
  hash: string
`},
	"NewOpaqueToken": {Fn: NewOpaqueToken, Usage: `
out:
  token: string
  hash: string
`},
	"IssueToken": {Fn: IssueToken, Usage: `
in:
  claims: any
out:
  access-token: string
  expires-at: time.Time
`},
	"RefreshToken": {Fn: RefreshToken, Usage: `
in:
  claims: any
out:
  refresh-token: string
  expires-at: time.Time
`},
	"VerifyToken": {Fn: VerifyToken, Usage: `
in:
  token: string
out:
  claims: map[string]any
`},
	"CreateRefresh": {Fn: CreateRefresh, Usage: `
in:
  token: string
  claims: any
  expires-at: time.Time
`},
	"Logout": {Fn: Logout, Usage: `
in:
  refresh-token: string
out:
  success: bool
`},
	"RefreshRotate": {Fn: RefreshRotate, Usage: `
in:
  refresh-token: string
  detect-reuse-logout-all: bool
out:
  access-token: string
  refresh-token: string
  expires-at: time.Time
`},
}
