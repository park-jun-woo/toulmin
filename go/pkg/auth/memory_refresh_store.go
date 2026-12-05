//ff:type feature=auth type=model
//ff:what memoryRefreshStore — 시험/개발용 in-memory RefreshStore
package auth

import "sync"

// memoryRefreshStore keeps refresh-token rows in a map keyed by sha256 hash.
// Intended for tests and zero-config dev. Production deployments use the
// yongol-generated postgres RefreshStore backed by user sqlc Queries.
type memoryRefreshStore struct {
	mu   sync.Mutex
	rows map[string]*memoryRefreshRow
}
