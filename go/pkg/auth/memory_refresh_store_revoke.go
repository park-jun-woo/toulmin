//ff:func feature=auth type=util control=sequence
//ff:what memoryRefreshStore.Revoke — token 하나를 폐기한다 (idempotent)
package auth

import (
	"context"
	"time"
)

// Revoke marks the token revoked when it exists and is still active.
func (s *memoryRefreshStore) Revoke(_ context.Context, token string) error {
	hash := HashRefreshToken(token)
	s.mu.Lock()
	defer s.mu.Unlock()
	if row, ok := s.rows[hash]; ok && row.revokedAt == nil {
		now := time.Now()
		row.revokedAt = &now
	}
	return nil
}
