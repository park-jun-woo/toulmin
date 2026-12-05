//ff:func feature=engine type=parser control=iteration dimension=1
//ff:what TestParseUsageParams — non-map section, non-scalar type, duplicate name, invalid param
package toulmin

import (
	"strings"
	"testing"
)

func TestParseUsageParams(t *testing.T) {
	cases := map[string]string{
		"in: [a]":                      "must be a map",
		"in:\n  a: [x]":                "type must be a string",
		"in:\n  a: string\n  a: int64": "duplicate name",
		"in:\n  user-id: \"1+2\"":      "not a Go type",
	}
	for src, msg := range cases {
		if _, err := ParseUsage(src); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%q: want %q, got %v", src, msg, err)
		}
	}
	u, err := ParseUsage("in:\n  token-hash: string\n  user-id: int64\n")
	if err != nil || len(u.In) != 2 || u.In[1].Name != "user-id" {
		t.Fatalf("got %#v %v", u, err)
	}
}
