//ff:func feature=auth type=util control=iteration dimension=1
//ff:what matchClaims — 저장된 JSON claims 가 matcher 의 key/value 를 모두 가지는지 (최상위 얕은 비교)
package auth

import "encoding/json"

// matchClaims returns true when every key/value in matcher is present in
// the stored JSON claims (shallow equality on top-level keys).
func matchClaims(stored json.RawMessage, matcher ClaimMatcher) bool {
	var m map[string]any
	if err := decodeJSONNumber(stored, &m); err != nil {
		return false
	}
	for k, want := range matcher {
		got, ok := m[k]
		if !ok {
			return false
		}
		// Compare via JSON serialization so numeric types coerce uniformly;
		// stored numbers stay json.Number, so large integers compare exactly.
		a, _ := json.Marshal(got)
		b, _ := json.Marshal(want)
		if string(a) != string(b) {
			return false
		}
	}
	return true
}
