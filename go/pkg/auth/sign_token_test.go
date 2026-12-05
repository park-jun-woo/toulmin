//ff:func feature=auth type=util control=sequence
//ff:what TestSignToken — claims+exp 로 HS256 서명, 비밀·TTL·claims 오류는 각각 오류
package auth

import (
	"strings"
	"testing"
	"time"
)

func TestSignToken(t *testing.T) {
	useJWTConfig(t)
	cfg := currentConfig()
	before := time.Now()
	tok, exp, err := signToken(cfg, time.Minute, "AccessTTL", sampleClaim{UserID: 5})
	if err != nil || tok == "" {
		t.Fatalf("signToken: %q, %v", tok, err)
	}
	if exp.Before(before.Add(time.Minute)) || exp.After(time.Now().Add(time.Minute)) {
		t.Fatalf("exp %v not now+1m", exp)
	}
	claims, err := parseToken(tok)
	if err != nil || claims["user_id"] != 5.0 || int64(claims["exp"].(float64)) != exp.Unix() {
		t.Fatalf("parse back: %v, %v", claims, err)
	}

	if _, _, err := signToken(Config{}, time.Minute, "AccessTTL", nil); err == nil {
		t.Fatal("expected secret error")
	}
	if _, _, err := signToken(cfg, 0, "RefreshTTL", nil); err == nil || err.Error() != "auth: RefreshTTL not configured" {
		t.Fatalf("ttl: %v", err)
	}
	if _, _, err := signToken(cfg, time.Minute, "AccessTTL", "scalar"); err == nil || !strings.HasPrefix(err.Error(), "auth: marshal claims:") {
		t.Fatalf("claims: %v", err)
	}
}
