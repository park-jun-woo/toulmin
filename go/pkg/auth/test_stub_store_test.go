//ff:type feature=auth type=model
//ff:what stubStore — 시험용 RefreshStore: Consume·Create·Revoke 결과를 필드로 정한다
package auth

import "encoding/json"

// stubStore returns fixed results from Consume, Create and Revoke; RevokeAll
// goes to the embedded RefreshStore.
type stubStore struct {
	RefreshStore
	consumeRaw json.RawMessage
	consumeErr error
	createErr  error
	revokeErr  error
}
