//ff:func feature=auth type=util control=sequence
//ff:what TestMarshalJSON — json.RawMessage 는 그대로, 그 밖은 json.Marshal
package auth

import (
	"encoding/json"
	"testing"
)

func TestMarshalJSON(t *testing.T) {
	raw := json.RawMessage(`not json at all`)
	if got, err := marshalJSON(raw); err != nil || string(got) != string(raw) {
		t.Fatalf("RawMessage: %s, %v", got, err)
	}
	if got, err := marshalJSON([]int{1, 2}); err != nil || string(got) != `[1,2]` {
		t.Fatalf("slice: %s, %v", got, err)
	}
}
