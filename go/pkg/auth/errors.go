//ff:type feature=auth type=model
//ff:what auth 패키지 sentinel errors (RefreshStore 구현체 공용)
package auth

import "errors"

// ErrEmptyMatcher is returned by RefreshStore.RevokeAll when the matcher is
// empty. Prevents accidental full-table revocation.
var ErrEmptyMatcher = errors.New("refresh store: empty matcher rejected")

// ErrRefreshTokenNotFound — token absent or expired.
var ErrRefreshTokenNotFound = errors.New("refresh token not found or revoked")

// ErrRefreshTokenReused — token previously revoked but presented again.
// Indicates potential token theft; RefreshRotate with
// detect-reuse-logout-all revokes the whole claim family.
var ErrRefreshTokenReused = errors.New("refresh token reuse detected")

// ErrNoPasswordHash — VerifyPassword evidence when password-hash is empty
// (no such account, or an account without a password).
var ErrNoPasswordHash = errors.New("auth: no password hash")
