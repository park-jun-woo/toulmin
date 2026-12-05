//ff:func feature=auth type=util control=sequence
//ff:what stubStore.Consume — 정해 둔 claims·오류를 돌려준다
package auth

import (
	"context"
	"encoding/json"
)

func (s *stubStore) Consume(context.Context, string) (json.RawMessage, error) {
	return s.consumeRaw, s.consumeErr
}
