//ff:func feature=auth type=util control=sequence
//ff:what stubStore.Create — 정해 둔 오류를 돌려준다
package auth

import (
	"context"
	"time"
)

func (s *stubStore) Create(context.Context, string, any, time.Time) error {
	return s.createErr
}
