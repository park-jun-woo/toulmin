//ff:func feature=auth type=util control=sequence
//ff:what revokeReuseFamily — 재사용된 refresh token 의 claims 와 같은 활성 token 을 모두 폐기한다 (최선 노력)
package auth

import (
	"context"
	"encoding/json"
)

// revokeReuseFamily decodes the reused row's claims and revokes every active
// token carrying the same claim set. Claims that are not a non-empty JSON
// object are skipped, and a RevokeAll error is ignored: the reuse error that
// RefreshRotate returns is what matters to the caller.
func revokeReuseFamily(ctx context.Context, store RefreshStore, claimsRaw json.RawMessage) {
	var matcher ClaimMatcher
	if err := decodeJSONNumber(claimsRaw, &matcher); err != nil || len(matcher) == 0 {
		return
	}
	_ = store.RevokeAll(ctx, matcher)
}
