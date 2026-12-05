//ff:func feature=auth type=util control=sequence
//ff:what TestNewMemoryRefreshStore — 빈 memoryRefreshStore 를 만들고 store 마다 독립이다
package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNewMemoryRefreshStore(t *testing.T) {
	a, b := NewMemoryRefreshStore(), NewMemoryRefreshStore()
	ms, ok := a.(*memoryRefreshStore)
	if !ok || len(ms.rows) != 0 {
		t.Fatalf("want empty *memoryRefreshStore, got %#v", a)
	}
	ctx := context.Background()
	if err := a.Create(ctx, "t", nil, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Consume(ctx, "t"); !errors.Is(err, ErrRefreshTokenNotFound) {
		t.Fatalf("stores must be independent, got %v", err)
	}
}
