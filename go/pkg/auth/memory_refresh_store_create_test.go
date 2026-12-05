//ff:func feature=auth type=util control=sequence
//ff:what TestMemoryRefreshStoreCreate — 해시 키로 claims·만료를 저장하고 마샬 불가 claims 는 오류
package auth

import (
	"context"
	"testing"
	"time"
)

func TestMemoryRefreshStoreCreate(t *testing.T) {
	s := NewMemoryRefreshStore().(*memoryRefreshStore)
	ctx := context.Background()
	exp := time.Now().Add(time.Hour)
	if err := s.Create(ctx, "plain", sampleClaim{UserID: 1}, exp); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, ok := s.rows["plain"]; ok {
		t.Fatal("plaintext token must not be a key")
	}
	row, ok := s.rows[HashRefreshToken("plain")]
	if !ok || !row.expiresAt.Equal(exp) || row.revokedAt != nil || string(row.claims) != `{"user_id":1,"email":"","role":"","org_id":0}` {
		t.Fatalf("row: %+v", row)
	}
	if err := s.Create(ctx, "bad", make(chan int), exp); err == nil {
		t.Fatal("expected marshal error")
	}
}
