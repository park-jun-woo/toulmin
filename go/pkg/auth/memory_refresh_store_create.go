//ff:func feature=auth type=util control=sequence
//ff:what memoryRefreshStore.Create — token 해시를 키로 claims·만료 시각을 저장한다
package auth

import (
	"context"
	"time"
)

// Create stores claims under the sha256 hash of token.
func (s *memoryRefreshStore) Create(_ context.Context, token string, claims any, expiresAt time.Time) error {
	raw, err := MarshalClaimsJSON(claims)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows[HashRefreshToken(token)] = &memoryRefreshRow{
		claims:    raw,
		expiresAt: expiresAt,
	}
	return nil
}
