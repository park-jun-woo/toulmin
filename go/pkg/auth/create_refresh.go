//ff:func feature=auth type=util control=sequence
//ff:what CreateRefresh — do: 패키지 기본 RefreshStore 에 새 refresh token 행을 저장한다
package auth

import (
	"errors"
	"time"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// CreateRefresh is a do: it persists the input refresh-token (with optional
// claims and its expires-at) on the package-level RefreshStore installed via
// Init — the Login flow is RefreshToken → CreateRefresh. An unset store or a
// store error stops the workflow.
func CreateRefresh(ctx toulmin.Context, specs toulmin.Specs) error {
	token, err := toulmin.Arg[string](ctx, specs, "token")
	if err != nil {
		return err
	}
	expiresAt, err := toulmin.Arg[time.Time](ctx, specs, "expires-at")
	if err != nil {
		return err
	}
	claims, _ := specs.Get(ctx, "claims")
	store := currentStore()
	if store == nil {
		return errors.New("auth: refresh store not configured (call auth.Init first)")
	}
	return store.Create(toulmin.GoContext(ctx), token, claims, expiresAt)
}
