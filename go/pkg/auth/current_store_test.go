//ff:func feature=auth type=util control=sequence
//ff:what TestCurrentStore — currentStore 가 Init 으로 주입한 store 를 돌려준다 (없으면 nil)
package auth

import "testing"

func TestCurrentStore(t *testing.T) {
	if currentStore() != nil {
		t.Fatal("no store installed: want nil")
	}
	s := NewMemoryRefreshStore()
	useStore(t, s)
	if currentStore() != s {
		t.Fatal("want the installed store")
	}
}
