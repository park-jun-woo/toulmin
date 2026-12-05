//ff:func feature=auth type=util control=iteration dimension=1
//ff:what memoryRefreshStore.RevokeAll — matcher 와 맞는 활성 token 을 모두 폐기한다 (빈 matcher 거부)
package auth

import (
	"context"
	"time"
)

// RevokeAll revokes every active row whose claims contain matcher. An empty
// matcher is rejected with ErrEmptyMatcher.
func (s *memoryRefreshStore) RevokeAll(_ context.Context, matcher ClaimMatcher) error {
	if len(matcher) == 0 {
		return ErrEmptyMatcher
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, row := range s.rows {
		if row.revokedAt != nil {
			continue
		}
		if matchClaims(row.claims, matcher) {
			now := time.Now()
			row.revokedAt = &now
		}
	}
	return nil
}
