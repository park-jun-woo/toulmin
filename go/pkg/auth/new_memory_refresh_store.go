//ff:func feature=auth type=util control=sequence
//ff:what NewMemoryRefreshStore — 빈 in-memory RefreshStore 를 만든다
package auth

// NewMemoryRefreshStore returns a RefreshStore backed by an in-memory map.
func NewMemoryRefreshStore() RefreshStore {
	return &memoryRefreshStore{rows: make(map[string]*memoryRefreshRow)}
}
