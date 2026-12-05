//ff:func feature=auth type=util control=iteration dimension=1
//ff:what TestMatchClaims — 모든 key/value 가 같으면 true, 깨진 JSON·없는 key·다른 값은 false
package auth

import (
	"encoding/json"
	"testing"
)

func TestMatchClaims(t *testing.T) {
	stored := json.RawMessage(`{"user_id":1,"role":"admin"}`)
	cases := []struct {
		stored  json.RawMessage
		matcher ClaimMatcher
		want    bool
	}{
		{stored, ClaimMatcher{"user_id": int64(1), "role": "admin"}, true},
		{stored, ClaimMatcher{"user_id": 1.0}, true},
		{stored, ClaimMatcher{"org_id": int64(1)}, false},
		{stored, ClaimMatcher{"user_id": int64(2)}, false},
		{json.RawMessage(`{"user_id":9007199254740993}`), ClaimMatcher{"user_id": int64(9007199254740993)}, true},
		{json.RawMessage(`{"user_id":9007199254740993}`), ClaimMatcher{"user_id": int64(9007199254740992)}, false},
		{json.RawMessage(`not json`), ClaimMatcher{"user_id": int64(1)}, false},
	}
	for i, c := range cases {
		if got := matchClaims(c.stored, c.matcher); got != c.want {
			t.Errorf("case %d: got %v, want %v", i, got, c.want)
		}
	}
}
