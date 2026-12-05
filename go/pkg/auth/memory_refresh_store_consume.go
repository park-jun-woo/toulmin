//ff:func feature=auth type=util control=sequence
//ff:what memoryRefreshStore.Consume — 활성 token 을 1회 소비(폐기)하고 claims 를 돌려준다 (재사용 감지)
package auth

import (
	"context"
	"encoding/json"
	"time"
)

// Consume marks an active token revoked and returns its claims. A missing or
// expired token is ErrRefreshTokenNotFound; an already-revoked one returns
// its claims with ErrRefreshTokenReused.
func (s *memoryRefreshStore) Consume(_ context.Context, token string) (json.RawMessage, error) {
	hash := HashRefreshToken(token)
	s.mu.Lock()
	defer s.mu.Unlock()
	row, ok := s.rows[hash]
	if !ok {
		return nil, ErrRefreshTokenNotFound
	}
	if row.revokedAt != nil {
		return row.claims, ErrRefreshTokenReused
	}
	if time.Now().After(row.expiresAt) {
		return nil, ErrRefreshTokenNotFound
	}
	now := time.Now()
	row.revokedAt = &now
	return row.claims, nil
}
