//ff:func feature=auth type=util control=iteration dimension=1
//ff:what TestMarshalClaimsJSON — nil → {}, []byte 그대로, 그 밖은 JSON, 마샬 불가는 오류
package auth

import (
	"encoding/json"
	"testing"
)

func TestMarshalClaimsJSON(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{nil, `{}`},
		{[]byte(`{"a":1}`), `{"a":1}`},
		{json.RawMessage(`{"b":2}`), `{"b":2}`},
		{map[string]any{"c": 3}, `{"c":3}`},
	}
	for _, c := range cases {
		got, err := MarshalClaimsJSON(c.in)
		if err != nil || string(got) != c.want {
			t.Errorf("MarshalClaimsJSON(%v) = %s, %v; want %s", c.in, got, err, c.want)
		}
	}
	if _, err := MarshalClaimsJSON(make(chan int)); err == nil {
		t.Fatal("expected marshal error for chan")
	}
}
