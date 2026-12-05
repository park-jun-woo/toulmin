//ff:func feature=auth type=util control=sequence
//ff:what TestJWTSecret — SecretEnv 미설정·빈 비밀은 오류, 설정되면 매 호출 환경 변수를 읽는다
package auth

import "testing"

func TestJWTSecret(t *testing.T) {
	if _, err := jwtSecret(Config{}); err == nil {
		t.Fatal("expected error when SecretEnv is not configured")
	}
	t.Setenv("AUTH_TEST_SECRET", "")
	if _, err := jwtSecret(Config{SecretEnv: "AUTH_TEST_SECRET"}); err == nil || err.Error() != "auth: AUTH_TEST_SECRET not set" {
		t.Fatalf("empty secret: %v", err)
	}
	t.Setenv("AUTH_TEST_SECRET", "s1")
	if got, err := jwtSecret(Config{SecretEnv: "AUTH_TEST_SECRET"}); err != nil || got != "s1" {
		t.Fatalf("got %q, %v", got, err)
	}
	t.Setenv("AUTH_TEST_SECRET", "s2")
	if got, _ := jwtSecret(Config{SecretEnv: "AUTH_TEST_SECRET"}); got != "s2" {
		t.Fatalf("rotation: got %q", got)
	}
}
