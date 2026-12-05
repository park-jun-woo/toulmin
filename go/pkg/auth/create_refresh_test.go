//ff:func feature=auth type=util control=sequence
//ff:what TestCreateRefresh — 입력 오류, store 미설정은 오류, 설정되면 기본 store 에 저장해 Consume 할 수 있다
package auth

import (
	"context"
	"testing"
	"time"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestCreateRefresh(t *testing.T) {
	ctx := toulmin.NewContext()
	exp := toulmin.InSpec{Name: "expires-at", Value: time.Now().Add(time.Hour)}
	tok := toulmin.InSpec{Name: "token", Value: "t"}
	if err := CreateRefresh(ctx, toulmin.Specs{exp}); err == nil {
		t.Fatal("expected missing token error")
	}
	if err := CreateRefresh(ctx, toulmin.Specs{tok}); err == nil {
		t.Fatal("expected missing expires-at error")
	}
	useStore(t, nil)
	if err := CreateRefresh(ctx, toulmin.Specs{tok, exp}); err == nil {
		t.Fatal("expected error without Init")
	}
	s := NewMemoryRefreshStore()
	useStore(t, s)
	claims := toulmin.InSpec{Name: "claims", Value: sampleClaim{UserID: 3}}
	if err := CreateRefresh(ctx, toulmin.Specs{tok, exp, claims}); err != nil {
		t.Fatalf("CreateRefresh: %v", err)
	}
	raw, err := s.Consume(context.Background(), "t")
	if err != nil || string(raw) != `{"user_id":3,"email":"","role":"","org_id":0}` {
		t.Fatalf("Consume: %s, %v", raw, err)
	}
}
