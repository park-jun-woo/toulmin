//ff:func feature=auth type=util control=sequence
//ff:what stubStore.Revoke — 정해 둔 오류를 돌려준다
package auth

import "context"

func (s *stubStore) Revoke(context.Context, string) error {
	return s.revokeErr
}
