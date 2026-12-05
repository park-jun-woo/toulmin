//ff:func feature=auth type=util control=sequence
//ff:what TestRevokeReuseFamily — 같은 claims 의 활성 token 을 모두 폐기하고, 깨진·빈 claims 는 건너뛴다
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestRevokeReuseFamily(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryRefreshStore()
	exp := time.Now().Add(time.Hour)
	_ = store.Create(ctx, "a", sampleClaim{UserID: 1}, exp)
	_ = store.Create(ctx, "b", sampleClaim{UserID: 2}, exp)

	revokeReuseFamily(ctx, store, json.RawMessage(`not json`))
	revokeReuseFamily(ctx, store, json.RawMessage(`{}`))
	revokeReuseFamily(ctx, store, nil)

	raw, _ := json.Marshal(sampleClaim{UserID: 1})
	revokeReuseFamily(ctx, store, raw)
	if _, err := store.Consume(ctx, "a"); !errors.Is(err, ErrRefreshTokenReused) {
		t.Fatalf("a: want reused, got %v", err)
	}
	if _, err := store.Consume(ctx, "b"); err != nil {
		t.Fatalf("b: want clean consume, got %v", err)
	}
}
