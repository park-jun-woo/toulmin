//ff:func feature=auth type=util control=sequence
//ff:what Logout — do: 기본 RefreshStore 에서 refresh token 을 폐기하고 success 를 낸다 (idempotent)
package auth

import (
	"errors"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// @func logout
// @error 500
// @description refresh token 폐기 (idempotent) — 이미 revoked/만료/미존재 모두 nil error

// Logout is a do: it revokes the input refresh-token on the package-level
// RefreshStore (see Init) and writes success = true. It is idempotent: an
// already-revoked, expired or unknown token succeeds, and a missing or empty
// refresh-token is a silent successful no-op (no server-side session to
// drop). An unset store or a store error stops the workflow (500).
func Logout(ctx toulmin.Context, specs toulmin.Specs) error {
	refreshToken, err := toulmin.OptArg[string](ctx, specs, "refresh-token")
	if err != nil {
		return err
	}
	store := currentStore()
	if store == nil {
		return errors.New("auth: refresh store not configured")
	}
	if refreshToken == "" {
		return specs.Set(ctx, "success", true)
	}
	if err := store.Revoke(toulmin.GoContext(ctx), refreshToken); err != nil {
		return err
	}
	return specs.Set(ctx, "success", true)
}
