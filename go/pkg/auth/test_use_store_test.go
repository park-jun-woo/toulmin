//ff:func feature=auth type=util control=sequence
//ff:what useStore — 시험용 기본 RefreshStore 를 주입하고 시험 끝에 비운다
package auth

import "testing"

// useStore installs store as the package-level RefreshStore and clears it
// when the test ends.
func useStore(t *testing.T, store RefreshStore) {
	t.Helper()
	Init(store)
	t.Cleanup(func() { Init(nil) })
}
