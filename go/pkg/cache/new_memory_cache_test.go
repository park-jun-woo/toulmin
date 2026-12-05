//ff:func feature=cache type=util control=sequence
//ff:what TestNewMemoryCache — returns an empty in-memory CacheModel
package cache

import (
	"context"
	"testing"
)

func TestNewMemoryCache(t *testing.T) {
	m := NewMemoryCache()
	if got, err := m.Get(context.Background(), "none"); err != nil || got != "" {
		t.Fatalf("fresh cache Get = %q, %v", got, err)
	}
}
