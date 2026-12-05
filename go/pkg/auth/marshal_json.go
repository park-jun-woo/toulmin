//ff:func feature=auth type=util control=sequence
//ff:what marshalJSON — json.RawMessage 는 그대로, 나머지는 json.Marshal
package auth

import "encoding/json"

// marshalJSON returns a json.RawMessage unchanged and marshals anything else.
func marshalJSON(v any) ([]byte, error) {
	if raw, ok := v.(json.RawMessage); ok {
		return raw, nil
	}
	return json.Marshal(v)
}
