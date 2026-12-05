//ff:func feature=cache type=util control=sequence
//ff:what TestMemoryCacheSet — stores the JSON encoding; an unencodable value is an error
package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryCacheSet(t *testing.T) {
	m := NewMemoryCache()
	ctx := context.Background()
	if err := m.Set(ctx, "k", map[string]int{"a": 1}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Get(ctx, "k"); got != `{"a":1}` {
		t.Fatalf("stored %q", got)
	}
	if err := m.Set(ctx, "bad", make(chan int), time.Minute); err == nil {
		t.Fatal("expected JSON error")
	}
}
