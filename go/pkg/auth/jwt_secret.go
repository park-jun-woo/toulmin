//ff:func feature=auth type=util control=sequence
//ff:what jwtSecret — Config.SecretEnv 가 가리키는 환경 변수에서 서명 비밀을 읽는다 (빈 값은 오류)
package auth

import (
	"errors"
	"fmt"
	"os"
)

// jwtSecret reads the signing secret from os.Getenv(cfg.SecretEnv) on every
// call so secrets may be rotated without re-configuring. An unset SecretEnv
// or an empty secret is an error.
func jwtSecret(cfg Config) (string, error) {
	if cfg.SecretEnv == "" {
		return "", errors.New("auth: SecretEnv not configured")
	}
	secret := os.Getenv(cfg.SecretEnv)
	if secret == "" {
		return "", fmt.Errorf("auth: %s not set", cfg.SecretEnv)
	}
	return secret, nil
}
