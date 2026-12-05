//ff:func feature=session type=util control=sequence
//ff:what TestNewMemorySession — returns an empty in-memory SessionModel
package session

import (
	"context"
	"testing"
)

func TestNewMemorySession(t *testing.T) {
	m := NewMemorySession()
	if got, err := m.Get(context.Background(), "none"); err != nil || got != "" {
		t.Fatalf("fresh session Get = %q, %v", got, err)
	}
}
