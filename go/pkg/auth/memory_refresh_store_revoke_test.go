//ff:func feature=auth type=util control=sequence
//ff:what TestMemoryRefreshStoreRevoke — 폐기 후 Consume 은 재사용, 두 번 폐기·미존재 폐기도 nil (폐기 시각 유지)
package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryRefreshStoreRevoke(t *testing.T) {
	s := NewMemoryRefreshStore().(*memoryRefreshStore)
	ctx := context.Background()
	if err := s.Create(ctx, "tok", nil, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.Revoke(ctx, "tok"); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	first := s.rows[HashRefreshToken("tok")].revokedAt
	if first == nil {
		t.Fatal("row not revoked")
	}
	if err := s.Revoke(ctx, "tok"); err != nil || s.rows[HashRefreshToken("tok")].revokedAt != first {
		t.Fatalf("second Revoke must be a no-op: %v", err)
	}
	if err := s.Revoke(ctx, "unknown"); err != nil {
		t.Fatalf("unknown token: %v", err)
	}
	if _, err := s.Consume(ctx, "tok"); !errors.Is(err, ErrRefreshTokenReused) {
		t.Fatalf("Consume after Revoke: %v", err)
	}
}
