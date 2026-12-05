//ff:func feature=auth type=util control=sequence
//ff:what HashRefreshToken — refresh token 의 sha256 hex 다이제스트 (RefreshStore 구현체 공용)
package auth

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashRefreshToken returns the sha256 hex digest of a refresh-token string.
// Shared by RefreshStore implementations so the DB never stores plaintext.
// Exported so yongol-generated postgres RefreshStore implementations can
// hash tokens identically to the memory reference implementation.
func HashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
