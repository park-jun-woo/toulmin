//ff:func feature=auth type=util control=iteration dimension=1
//ff:what TestRefreshRotate — 정상 회전·재사용 감지(전체 폐기)·각 실패 지점의 오류를 확인한다
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestRefreshRotate(t *testing.T) {
	useJWTConfig(t)
	ctx := toulmin.NewContext()
	claims := sampleClaim{UserID: 1, Email: "a@b.c", Role: "admin", OrgID: 42}
	in := func(tok string) toulmin.InSpec { return toulmin.InSpec{Name: "refresh-token", Value: tok} }
	outs := []toulmin.Spec{
		toulmin.OutSpec{Name: "access-token", Path: []string{"access"}},
		toulmin.OutSpec{Name: "refresh-token", Path: []string{"refresh"}},
		toulmin.OutSpec{Name: "expires-at", Path: []string{"exp"}},
	}

	if err := RefreshRotate(ctx, toulmin.Specs{}); err == nil {
		t.Fatal("expected missing-input error")
	}
	if err := RefreshRotate(ctx, toulmin.Specs{in("x"), toulmin.InSpec{Name: "detect-reuse-logout-all", Value: "yes"}}); err == nil {
		t.Fatal("expected detect-reuse-logout-all type error")
	}
	if err := RefreshRotate(ctx, toulmin.Specs{in("x")}); err == nil || !strings.Contains(err.Error(), "store not configured") {
		t.Fatalf("no store: %v", err)
	}

	store := NewMemoryRefreshStore()
	useStore(t, store)
	if err := RefreshRotate(ctx, toulmin.Specs{in("")}); err == nil || err.Error() != "auth: empty refresh token" {
		t.Fatalf("empty token: %v", err)
	}
	if err := RefreshRotate(ctx, toulmin.Specs{in("garbage.not.jwt")}); err == nil || !strings.HasPrefix(err.Error(), "auth: verify refresh token:") {
		t.Fatalf("invalid JWT: %v", err)
	}
	unstored, _, _ := signToken(currentConfig(), time.Hour, "RefreshTTL", claims)
	if err := RefreshRotate(ctx, toulmin.Specs{in(unstored)}); !errors.Is(err, ErrRefreshTokenNotFound) {
		t.Fatalf("unstored token: %v", err)
	}

	// Happy path: outputs written, new refresh row persisted, old one consumed.
	tok := storedRefresh(t, store, claims, 2*time.Hour)
	if err := RefreshRotate(ctx, append(toulmin.Specs{in(tok)}, outs...)); err != nil {
		t.Fatalf("RefreshRotate: %v", err)
	}
	access, _ := ctx.Get("access")
	newRefresh, _ := ctx.Get("refresh")
	exp, _ := ctx.Get("exp")
	got, err := parseToken(access.(string))
	if err != nil || got["user_id"] != json.Number("1") || got["org_id"] != json.Number("42") {
		t.Fatalf("new access claims: %v, %v", got, err)
	}
	if e, ok := exp.(time.Time); !ok || e.Before(time.Now().Add(59*time.Minute)) {
		t.Fatalf("expires-at: %v", exp)
	}
	if raw, err := store.Consume(context.Background(), newRefresh.(string)); err != nil || !strings.Contains(string(raw), `"user_id":1`) {
		t.Fatalf("new refresh not persisted: %s, %v", raw, err)
	}

	// Reuse without detection: only the reuse error.
	if err := RefreshRotate(ctx, toulmin.Specs{in(tok)}); !errors.Is(err, ErrRefreshTokenReused) {
		t.Fatalf("reuse: %v", err)
	}
	// Reuse with detection: the whole claim family is revoked.
	sibling := storedRefresh(t, store, claims, 3*time.Hour)
	detect := toulmin.InSpec{Name: "detect-reuse-logout-all", Value: true}
	if err := RefreshRotate(ctx, toulmin.Specs{in(tok), detect}); !errors.Is(err, ErrRefreshTokenReused) {
		t.Fatalf("reuse with detection: %v", err)
	}
	if _, err := store.Consume(context.Background(), sibling); !errors.Is(err, ErrRefreshTokenReused) {
		t.Fatalf("sibling not revoked: %v", err)
	}

	// Output failures, one per output.
	for i := range outs {
		bad := append(toulmin.Specs{}, outs...)
		bad[i] = toulmin.OutSpec{Name: outs[i].(toulmin.OutSpec).Name}
		if err := RefreshRotate(ctx, append(toulmin.Specs{in(storedRefresh(t, store, claims, time.Duration(4+i)*time.Hour))}, bad...)); err == nil {
			t.Errorf("expected output error for %s", outs[i].(toulmin.OutSpec).Name)
		}
	}

	// Signing and persistence failures via a stub store.
	raw, _ := json.Marshal(claims)
	useStore(t, &stubStore{consumeRaw: json.RawMessage(`"scalar"`)})
	if err := RefreshRotate(ctx, toulmin.Specs{in(tok)}); err == nil || !strings.HasPrefix(err.Error(), "auth: issue access token:") {
		t.Fatalf("access signing: %v", err)
	}
	boom := errors.New("db down")
	useStore(t, &stubStore{consumeRaw: raw, createErr: boom})
	if err := RefreshRotate(ctx, toulmin.Specs{in(tok)}); !errors.Is(err, boom) || !strings.HasPrefix(err.Error(), "auth: persist new refresh token:") {
		t.Fatalf("persist: %v", err)
	}
	useStore(t, &stubStore{consumeRaw: raw})
	Configure(Config{SecretEnv: "JWT_SECRET", AccessTTL: time.Minute})
	if err := RefreshRotate(ctx, toulmin.Specs{in(tok)}); err == nil || !strings.HasPrefix(err.Error(), "auth: issue refresh token:") {
		t.Fatalf("refresh signing: %v", err)
	}
}
