//ff:func feature=auth type=util control=sequence
//ff:what RefreshRotate — do: refresh token 1회용 회전 (Verify → Consume → Issue+Refresh+Create)
package auth

import (
	"errors"
	"fmt"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// @func refreshRotate
// @error 401
// @description refresh token 1회용 회전 (Verify → Consume → Issue+Refresh+Create)

// RefreshRotate is a do performing the one-time-use refresh rotation on the
// package-level RefreshStore (see Init):
//
//  1. verify the input refresh-token (HS256 signature + expiry);
//  2. store.Consume — atomic "revoke + return claims". Reuse surfaces as
//     ErrRefreshTokenReused; when detect-reuse-logout-all is true, every
//     active token sharing the same claim set is revoked first;
//  3. sign a new access token (AccessTTL) and refresh token (RefreshTTL)
//     carrying the claims unchanged;
//  4. store.Create — persist the new refresh row under the same claims.
//
// It writes access-token, refresh-token and expires-at (the new refresh
// token's expiry). Claims are passed through as raw JSON and never decoded,
// so the function stays claim-schema-agnostic. Every failure stops the
// workflow (callers map it to 401).
func RefreshRotate(ctx toulmin.Context, specs toulmin.Specs) error {
	refreshToken, err := toulmin.Arg[string](ctx, specs, "refresh-token")
	if err != nil {
		return err
	}
	detectReuseLogoutAll, err := toulmin.OptArg[bool](ctx, specs, "detect-reuse-logout-all")
	if err != nil {
		return err
	}
	store := currentStore()
	if store == nil {
		return errors.New("auth: refresh store not configured")
	}
	if refreshToken == "" {
		return errors.New("auth: empty refresh token")
	}
	if _, err := parseToken(refreshToken); err != nil {
		return fmt.Errorf("auth: verify refresh token: %w", err)
	}

	goCtx := toulmin.GoContext(ctx)
	claimsRaw, err := store.Consume(goCtx, refreshToken)
	if errors.Is(err, ErrRefreshTokenReused) && detectReuseLogoutAll {
		revokeReuseFamily(goCtx, store, claimsRaw)
	}
	if err != nil {
		return err
	}

	cfg := currentConfig()
	access, _, err := signToken(cfg, cfg.AccessTTL, "AccessTTL", claimsRaw)
	if err != nil {
		return fmt.Errorf("auth: issue access token: %w", err)
	}
	refresh, exp, err := signToken(cfg, cfg.RefreshTTL, "RefreshTTL", claimsRaw)
	if err != nil {
		return fmt.Errorf("auth: issue refresh token: %w", err)
	}
	if err := store.Create(goCtx, refresh, claimsRaw, exp); err != nil {
		return fmt.Errorf("auth: persist new refresh token: %w", err)
	}

	if err := specs.Set(ctx, "access-token", access); err != nil {
		return err
	}
	if err := specs.Set(ctx, "refresh-token", refresh); err != nil {
		return err
	}
	return specs.Set(ctx, "expires-at", exp)
}
