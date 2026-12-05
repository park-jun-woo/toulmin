//ff:func feature=auth type=util control=sequence
//ff:what TestGenerateResetToken — 64자 hex 토큰을 token 으로 내고 매번 다르며, 출력 실패는 오류
package auth

import (
	"encoding/hex"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestGenerateResetToken(t *testing.T) {
	ctx := toulmin.NewContext()
	specs := toulmin.Specs{toulmin.OutSpec{Name: "token", Path: []string{"tok"}}}
	if err := GenerateResetToken(ctx, specs); err != nil {
		t.Fatalf("GenerateResetToken: %v", err)
	}
	v, _ := ctx.Get("tok")
	first, _ := v.(string)
	if b, err := hex.DecodeString(first); err != nil || len(first) != 64 || len(b) != 32 {
		t.Fatalf("token %q is not 64 hex chars", first)
	}
	_ = GenerateResetToken(ctx, specs)
	if v, _ := ctx.Get("tok"); v == first {
		t.Fatal("two tokens must differ")
	}
	if err := GenerateResetToken(ctx, toulmin.Specs{}); err != nil {
		t.Fatalf("undeclared output must be a no-op: %v", err)
	}
	if err := GenerateResetToken(ctx, toulmin.Specs{toulmin.OutSpec{Name: "token"}}); err == nil {
		t.Fatal("expected output error")
	}
}
