//ff:func feature=session type=util control=sequence
//ff:what TestMemorySessionGet — live key → value; absent or expired key → ""
package session

import (
	"context"
	"testing"
	"time"
)

func TestMemorySessionGet(t *testing.T) {
	m := NewMemorySession()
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
