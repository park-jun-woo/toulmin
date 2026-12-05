//ff:type feature=auth type=model
//ff:what ClaimMatcher — RevokeAll 대상 행을 고르는 claims key/value 집합
package auth

// ClaimMatcher selects refresh-token rows whose stored JSONB claims contain
// every key/value in the matcher. Postgres implementations use the `@>`
// containment operator; memory implementations walk the map.
type ClaimMatcher map[string]any
