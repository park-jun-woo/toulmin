//ff:func feature=auth type=util control=sequence
//ff:what MarshalClaimsJSON — passthrough claims 를 JSON blob 으로 정규화한다 (nil → "{}")
package auth

// MarshalClaimsJSON normalizes passthrough claims to a JSON blob. nil claims
// becomes "{}" so JSONB columns never receive NULL. Exported for reuse by
// yongol-generated RefreshStore implementations.
func MarshalClaimsJSON(in any) ([]byte, error) {
	if in == nil {
		return []byte(`{}`), nil
	}
	if raw, ok := in.([]byte); ok {
		return raw, nil
	}
	// json.RawMessage and other types go through marshalJSON.
	return marshalJSON(in)
}
