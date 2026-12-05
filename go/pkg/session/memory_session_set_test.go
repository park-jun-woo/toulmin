//ff:func feature=session type=util control=sequence
//ff:what TestMemorySessionSet — stores the JSON encoding; an unencodable value is an error
package session

import (
	"context"
	"testing"
	"time"
)

func TestMemorySessionSet(t *testing.T) {
	m := NewMemorySession()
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
