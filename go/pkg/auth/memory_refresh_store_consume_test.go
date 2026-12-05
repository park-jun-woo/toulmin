//ff:func feature=auth type=util control=sequence
//ff:what TestMemoryRefreshStoreConsume — 1회 소비, 재사용은 claims 와 ErrRefreshTokenReused, 미존재·만료는 NotFound
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestMemoryRefreshStoreConsume(t *testing.T) {
	s := NewMemoryRefreshStore()
	ctx := context.Background()
	claims := sampleClaim{UserID: 1, Email: "a@b.c", Role: "admin", OrgID: 42}
	if err := s.Create(ctx, "tok", claims, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, err := s.Consume(ctx, "tok")
	if err != nil {
		t.Fatalf("Consume: %v", err)
	}
	var back sampleClaim
	if err := json.Unmarshal(got, &back); err != nil || back != claims {
		t.Fatalf("claims: %+v, %v", back, err)
	}
	again, err := s.Consume(ctx, "tok")
	if !errors.Is(err, ErrRefreshTokenReused) || len(again) == 0 {
		t.Fatalf("reuse: %s, %v", again, err)
	}
	if _, err := s.Consume(ctx, "missing"); !errors.Is(err, ErrRefreshTokenNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if err := s.Create(ctx, "old", claims, time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if raw, err := s.Consume(ctx, "old"); !errors.Is(err, ErrRefreshTokenNotFound) || raw != nil {
		t.Fatalf("expired: %s, %v", raw, err)
	}
}
