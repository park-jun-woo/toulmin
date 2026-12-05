//ff:func feature=cache type=util control=sequence
//ff:what TestMemoryCacheGet — live key → value; absent or expired key → ""
package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryCacheGet(t *testing.T) {
	m := NewMemoryCache()
	ctx := context.Background()
	_ = m.Set(ctx, "live", "v", time.Minute)
	_ = m.Set(ctx, "old", "v", -time.Second)
	if got, _ := m.Get(ctx, "live"); got != `"v"` {
		t.Fatalf("live = %q", got)
	}
	if got, _ := m.Get(ctx, "old"); got != "" {
		t.Fatalf("expired = %q", got)
	}
	if got, _ := m.Get(ctx, "none"); got != "" {
		t.Fatalf("absent = %q", got)
	}
}
