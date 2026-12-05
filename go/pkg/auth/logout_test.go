//ff:func feature=auth type=util control=iteration dimension=1
//ff:what TestLogout — refresh token 을 폐기하고 success 를 낸다 (idempotent, 빈 token no-op), store·입력·출력 오류는 멈춘다
package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestLogout(t *testing.T) {
	ctx := toulmin.NewContext()
	tokIn := toulmin.InSpec{Name: "refresh-token", Value: "plaintext.refresh.jwt"}
	out := toulmin.OutSpec{Name: "success", Path: []string{"ok"}}
	if err := Logout(ctx, toulmin.Specs{tokIn, out}); err == nil {
		t.Fatal("expected error without a store")
	}

	store := NewMemoryRefreshStore()
	useStore(t, store)
	_ = store.Create(context.Background(), "plaintext.refresh.jwt", nil, time.Now().Add(time.Hour))
	for i := 0; i < 2; i++ {
		ctx.Set("ok", nil)
		if err := Logout(ctx, toulmin.Specs{tokIn, out}); err != nil {
			t.Fatalf("Logout #%d: %v", i, err)
		}
		if v, _ := ctx.Get("ok"); v != true {
			t.Fatalf("Logout #%d: success = %v", i, v)
		}
	}
	if _, err := store.Consume(context.Background(), "plaintext.refresh.jwt"); !errors.Is(err, ErrRefreshTokenReused) {
		t.Fatalf("token not revoked: %v", err)
	}

	ctx.Set("ok", nil)
	if err := Logout(ctx, toulmin.Specs{out}); err != nil {
		t.Fatalf("missing token: %v", err)
	}
	if v, _ := ctx.Get("ok"); v != true {
		t.Fatalf("missing token: success = %v", v)
	}
	if err := Logout(ctx, toulmin.Specs{toulmin.InSpec{Name: "refresh-token", Value: int64(1)}}); err == nil {
		t.Fatal("expected type error")
	}
	if err := Logout(ctx, toulmin.Specs{toulmin.OutSpec{Name: "success"}}); err == nil {
		t.Fatal("expected output error on the empty-token path")
	}
	if err := Logout(ctx, toulmin.Specs{tokIn, toulmin.OutSpec{Name: "success"}}); err == nil {
		t.Fatal("expected output error on the revoke path")
	}

	boom := errors.New("db down")
	useStore(t, &stubStore{revokeErr: boom})
	if err := Logout(ctx, toulmin.Specs{tokIn, out}); !errors.Is(err, boom) {
		t.Fatalf("store error: %v", err)
	}
}
