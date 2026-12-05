//ff:func feature=auth type=util control=sequence
//ff:what currentStore — 패키지 기본 RefreshStore 스냅샷을 읽기 잠금 아래에서 돌려준다
package auth

// currentStore returns a snapshot of the package-level RefreshStore under a
// read-lock. Internal helper shared by RefreshRotate / Logout / CreateRefresh.
func currentStore() RefreshStore {
	storeMu.RLock()
	defer storeMu.RUnlock()
	return defaultStore
}
