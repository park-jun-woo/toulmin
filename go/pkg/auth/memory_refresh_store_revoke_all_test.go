//ff:func feature=auth type=util control=iteration dimension=1
//ff:what TestMemoryRefreshStoreRevokeAll — 빈 matcher 거부, 맞는 활성 행만 폐기, 이미 폐기된 행은 건너뛴다
package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryRefreshStoreRevokeAll(t *testing.T) {
	s := NewMemoryRefreshStore().(*memoryRefreshStore)
	ctx := context.Background()
	if err := s.RevokeAll(ctx, ClaimMatcher{}); !errors.Is(err, ErrEmptyMatcher) {
		t.Fatalf("empty matcher: %v", err)
	}
	exp := time.Now().Add(time.Hour)
	_ = s.Create(ctx, "a", sampleClaim{UserID: 1}, exp)
	_ = s.Create(ctx, "b", sampleClaim{UserID: 1}, exp)
	_ = s.Create(ctx, "c", sampleClaim{UserID: 2}, exp)
	_ = s.Create(ctx, "d", sampleClaim{UserID: 1}, exp)
	_ = s.Revoke(ctx, "d")
	before := s.rows[HashRefreshToken("d")].revokedAt

	if err := s.RevokeAll(ctx, ClaimMatcher{"user_id": int64(1)}); err != nil {
		t.Fatalf("RevokeAll: %v", err)
	}
	for _, tok := range []string{"a", "b"} {
		if _, err := s.Consume(ctx, tok); !errors.Is(err, ErrRefreshTokenReused) {
			t.Errorf("%s: want reused, got %v", tok, err)
		}
	}
	if s.rows[HashRefreshToken("d")].revokedAt != before {
		t.Error("already-revoked row must keep its revoke time")
	}
	if _, err := s.Consume(ctx, "c"); err != nil {
		t.Errorf("c: want clean consume, got %v", err)
	}
}
