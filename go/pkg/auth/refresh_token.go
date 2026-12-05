//ff:func feature=auth type=util control=sequence
//ff:what RefreshToken — do: claims 로 HS256 리프레시 토큰을 서명해 refresh-token·expires-at 으로 낸다
package auth

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// RefreshToken is a do: IssueToken with Config.RefreshTTL. It writes
// refresh-token and expires-at. It does not persist the token; store it with
// CreateRefresh (or the RefreshStore) so RefreshRotate can consume it.
func RefreshToken(ctx toulmin.Context, specs toulmin.Specs) error {
	claims, _ := specs.Get(ctx, "claims")
	cfg := currentConfig()
	token, exp, err := signToken(cfg, cfg.RefreshTTL, "RefreshTTL", claims)
	if err != nil {
		return err
	}
	if err := specs.Set(ctx, "refresh-token", token); err != nil {
		return err
	}
	return specs.Set(ctx, "expires-at", exp)
}
