//ff:type feature=auth type=model
//ff:what memoryRefreshRow — memoryRefreshStore 의 행 하나 (claims, 만료, 폐기 시각)
package auth

import (
	"encoding/json"
	"time"
)

// memoryRefreshRow is one stored refresh token.
type memoryRefreshRow struct {
	claims    json.RawMessage
	expiresAt time.Time
	revokedAt *time.Time
}
