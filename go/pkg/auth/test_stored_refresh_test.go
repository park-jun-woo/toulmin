//ff:func feature=auth type=util control=sequence
//ff:what storedRefresh — 시험용 refresh JWT 를 서명해 store 에 저장하고 돌려준다
package auth

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// storedRefresh signs a refresh JWT for claims under the current Config and
// persists it in store. useJWTConfig must have run. Distinct ttl values give
// distinct tokens for the same claims within one second.
func storedRefresh(t *testing.T, store RefreshStore, claims any, ttl time.Duration) string {
	t.Helper()
	token, exp, err := signToken(currentConfig(), ttl, "RefreshTTL", claims)
	if err != nil {
		t.Fatalf("signToken: %v", err)
	}
	raw, _ := json.Marshal(claims)
	if err := store.Create(context.Background(), token, raw, exp); err != nil {
		t.Fatalf("Create: %v", err)
	}
	return token
}
