//ff:func feature=auth type=util control=sequence
//ff:what Init — RefreshRotate·Logout·CreateRefresh 가 쓰는 패키지 기본 RefreshStore 를 주입한다
package auth

import "sync"

// defaultStore is the package-level RefreshStore used by RefreshRotate,
// Logout and CreateRefresh. Mirrors the singleton pattern used by
// cache.Init / session.Init so every DB-using package is wired identically:
//
//	auth.Init(<yongol-generated RefreshStore>)
var (
	storeMu      sync.RWMutex
	defaultStore RefreshStore
)

// Init sets the package-level RefreshStore. Called once at boot by
// yongol-generated main.go after constructing the user-sqlc-backed
// RefreshStore implementation.
func Init(store RefreshStore) {
	storeMu.Lock()
	defaultStore = store
	storeMu.Unlock()
}
