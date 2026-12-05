//ff:func feature=auth type=util control=sequence
//ff:what TestInit — Init 이 기본 RefreshStore 를 바꾸고 nil 로 비울 수 있다
package auth

import "testing"

func TestInit(t *testing.T) {
	t.Cleanup(func() { Init(nil) })
	s := NewMemoryRefreshStore()
	Init(s)
	if currentStore() != s {
		t.Fatal("Init did not install the store")
	}
	Init(nil)
	if currentStore() != nil {
		t.Fatal("Init(nil) did not clear the store")
	}
}
