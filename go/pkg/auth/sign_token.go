//ff:func feature=auth type=util control=sequence
//ff:what signToken — claims 에 exp(now+ttl)와 무작위 jti 를 넣어 HS256 JWT 로 서명한다 (IssueToken·RefreshToken·RefreshRotate 공용)
package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// signToken signs claims as an HS256 JWT whose `exp` is now + ttl and whose
// `jti` is 16 random bytes in hex, so two tokens signed from the same claims
// in the same second still differ (refresh-store rows never collide). ttlName
// names the Config field in the "not configured" error. The secret is checked
// before the TTL, as in the original IssueToken / RefreshToken.
func signToken(cfg Config, ttl time.Duration, ttlName string, claims any) (string, time.Time, error) {
	secret, err := jwtSecret(cfg)
	if err != nil {
		return "", time.Time{}, err
	}
	if ttl <= 0 {
		return "", time.Time{}, fmt.Errorf("auth: %s not configured", ttlName)
	}
	m, err := claimsToMap(claims)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth: marshal claims: %w", err)
	}
	exp := time.Now().Add(ttl)
	m["exp"] = exp.Unix()
	jti := make([]byte, 16)
	_, _ = rand.Read(jti) // never fails since Go 1.24
	m["jti"] = hex.EncodeToString(jti)
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, m).SignedString([]byte(secret))
	return signed, exp, err
}
