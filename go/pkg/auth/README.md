# pkg/auth

비밀번호 해싱/검증, 비밀번호 리셋 토큰, JWT 발급/검증, refresh token 회전·폐기, 인증 쿠키를 담당하는 인증 패키지. ssac `pkg/auth`를 toulmin rule/do 꼴로 옮긴 것이다.

## 개요

로그인, 회원가입, 비밀번호 리셋, 토큰 갱신, 로그아웃 플로우에서 쓰는 업무 단계를 TANGL에서 부를 수 있는 rule/do 함수로 제공한다(`Funcs`). 비밀번호는 `bcrypt`, 리셋 토큰은 `crypto/rand`, JWT는 HS256(`golang-jwt/jwt/v5`)을 쓴다. refresh token은 sha256 해시로만 저장되며 저장소(`RefreshStore`)는 `Init`으로 주입한다. 설정·저장소·쿠키 도우미는 평범한 Go API로 남는다.

- rule: `func(ctx toulmin.Context, specs toulmin.Specs) (float64, any)` — +1 성립, -1 불성립, 두 번째 값은 근거(실패 원인 error).
- do: `func(ctx toulmin.Context, specs toulmin.Specs) error` — error를 돌려주면 업무가 멈춘다. 출력은 호출 자리가 선언한 것만 쓴다.

## 함수 (`Funcs`)

| 이름 | 꼴 | in | out | 설명 |
|---|---|---|---|---|
| HashPassword | do | `password: string` | `hashed-password: string` | 평문 비밀번호를 bcrypt 해시로 변환 (cost = `bcrypt.DefaultCost`). 72바이트 초과 등 bcrypt 오류는 그대로 돌려준다 |
| VerifyPassword | rule | `password-hash: string` (선택), `password: string` | — | 해시와 평문이 일치하면 +1, 아니면 -1. 해시가 없거나 비면(없는 계정·비밀번호 없는 계정) `DummyHash`로 비교해 시간을 맞추고 -1, 근거 `ErrNoPasswordHash`. 그 밖의 근거는 bcrypt 오류 또는 입력 오류. `@error 401` |
| GenerateResetToken | do | — | `token: string`, `hash: string` | `NewOpaqueToken`과 같다(ssac `@func generateResetToken` 이름 유지) |
| NewOpaqueToken | do | — | `token: string`, `hash: string` | 32바이트 난수 hex 불투명 토큰(64자)과 그 SHA-256 hex(`crypto.HashToken`과 같은 값). 재설정·인증·2단계 대기·재인증 토큰용, 저장은 해시만 |
| IssueToken | do | `claims: any` (선택) | `access-token: string`, `expires-at: time.Time` | claims + `exp`(now + `AccessTTL`)로 HS256 액세스 토큰 서명 |
| RefreshToken | do | `claims: any` (선택) | `refresh-token: string`, `expires-at: time.Time` | 같은 방식으로 `RefreshTTL` 리프레시 토큰 서명. 저장은 하지 않는다(`CreateRefresh`) |
| CreateRefresh | do | `token: string`, `claims: any` (선택), `expires-at: time.Time` | — | 기본 store에 새 refresh token 행 저장(Login 흐름: `RefreshToken` → `CreateRefresh`). store 미설정·store 오류는 업무를 멈춘다 |
| VerifyToken | do | `token: string` | `claims: map[string]any` | HS256 서명·만료 검증 후 claim 집합을 낸다(JSON 숫자는 정수면 int64 — 2^53 넘는 ID도 정확히, 아니면 float64). 실패는 오류로 멈춘다 |
| Logout | do | `refresh-token: string` (선택) | `success: bool` | 기본 store에서 refresh token 폐기. idempotent — 이미 폐기·만료·미존재도 성공, 토큰이 없거나 빈 문자열이면 no-op 성공. store 미설정·store 오류는 멈춘다. `@error 500` |
| RefreshRotate | do | `refresh-token: string`, `detect-reuse-logout-all: bool` (선택) | `access-token: string`, `refresh-token: string`, `expires-at: time.Time` | 1회용 회전: 검증 → `Consume` → 새 access+refresh 서명 → `Create`. 재사용이면 `ErrRefreshTokenReused`; `detect-reuse-logout-all`이 참이면 같은 claims의 활성 token을 모두 폐기한 뒤 멈춘다. `expires-at`은 새 refresh token의 만료. `@error 401` |

`claims`는 JSON 태그를 단 구조체나 맵 등 JSON 객체로 마샬되는 값이면 된다. 서명·검증·refresh 회전·claims 비교 모두 숫자를 json.Number로 다뤄 2^53을 넘는 정수 ID도 잃지 않는다. 객체가 아닌 값은 오류다. 서명 비밀은 매 호출 `os.Getenv(Config.SecretEnv)`에서 읽는다(비밀 교체에 재설정 불필요). `SecretEnv` 미설정, 빈 비밀, TTL ≤ 0은 오류다. 검증은 HS256만 받아 alg 혼동·`alg=none` 공격을 막는다. 서명하는 모든 토큰에는 `exp`와 함께 무작위 `jti`(16바이트 hex)가 들어가 같은 claims·같은 초에 발급해도 토큰이 다르다(refresh store 행이 겹치지 않는다).

## Go API

| 이름 | 설명 |
|---|---|
| `Config`, `Configure(Config)` | `SecretEnv`, `AccessTTL`, `RefreshTTL`, `Mode`(`cookie`/`bearer`/`hybrid`, 빈 값은 bearer), `CookieAttrs`. 부팅 때 한 번 부른다(last-write-wins) |
| `CookieAttrs` | 쿠키 이름(기본 `__Host-access_token`/`__Host-refresh_token`), `SameSite`(기본 Lax), 쿠키 TTL(0이면 Config의 TTL) |
| `SetAuthCookies(c *gin.Context, access, refresh string)` | HttpOnly·Secure·SameSite 쿠키 발급. access는 `Path=/`, refresh는 `Path=/auth/refresh`. bearer·빈 모드는 no-op |
| `ClearAuthCookies(c *gin.Context)` | 같은 Path로 Max-Age=-1 삭제 쿠키 발급. bearer·빈 모드는 no-op |
| `ExtractAccessFromCookie(c)`, `ExtractRefreshFromCookie(c)` | 요청 쿠키에서 토큰을 꺼낸다(없으면 `""`) |
| `RefreshStore` | `Create` / `Consume` / `Revoke` / `RevokeAll` 저장소 계약. 구현은 yongol이 `interface.yaml`에서 codegen |
| `ClaimMatcher` | `RevokeAll` 대상 claims key/value 집합 |
| `Init(RefreshStore)` | `RefreshRotate`·`Logout`·`CreateRefresh`가 쓰는 기본 store 주입 |
| `NewMemoryRefreshStore()` | 시험·개발용 in-memory 구현 |
| `HashRefreshToken(token)`, `MarshalClaimsJSON(claims)` | store 구현체 공용 도우미(sha256 hex, claims JSON 정규화 — nil은 `{}`) |
| `ErrRefreshTokenNotFound`, `ErrRefreshTokenReused`, `ErrEmptyMatcher` | sentinel error |
| `DummyHash` | 타이밍 공격 방어용 bcrypt 더미 해시 상수 |

### DummyHash

로그인 흐름에서 이메일 조회가 미스(사용자 없음)했을 때도 공격자가 제출한 비밀번호를 `DummyHash`에 대해 `VerifyPassword`로 한 번 돌리는 용도. 두 분기(사용자 존재 / 부재) 모두 약 60ms의 bcrypt 비용을 지불하게 만들어, 응답 시간 차이로 이메일 존재 여부를 유추하는 공격을 차단한다. 해시의 평문은 도달 불가능한 센티넬이라 실제 사용자 입력과는 절대 일치하지 않는다.

주의: cost factor(`bcrypt.DefaultCost`)를 바꿀 경우, 두 분기의 타이밍 대칭이 깨지지 않도록 `DummyHash`도 함께 재생성해야 한다.

## 사용 예시

부팅:

```go
auth.Configure(auth.Config{
    SecretEnv:  "JWT_SECRET",
    AccessTTL:  15 * time.Minute,
    RefreshTTL: 168 * time.Hour,
    Mode:       "cookie",
})
auth.Init(refreshStore) // yongol 생성 RefreshStore 또는 auth.NewMemoryRefreshStore()
```

Go에서 rule/do 직접 호출:

```go
ctx := toulmin.NewContext()

err := auth.HashPassword(ctx, toulmin.Specs{
    toulmin.InSpec{Name: "password", Value: "s3cret"},
    toulmin.OutSpec{Name: "hashed-password", Path: []string{"hash"}},
})

hash, _ := ctx.Get("hash")
v, why := auth.VerifyPassword(ctx, toulmin.Specs{
    toulmin.InSpec{Name: "password-hash", Value: hash},
    toulmin.InSpec{Name: "password", Value: "s3cret"},
})
// v == 1 → 일치, v == -1 → 불일치(why 는 원인 error)

err = auth.IssueToken(ctx, toulmin.Specs{
    toulmin.InSpec{Name: "claims", Path: []string{"user"}},
    toulmin.OutSpec{Name: "access-token", Path: []string{"access"}},
    toulmin.OutSpec{Name: "expires-at", Path: []string{"access-exp"}},
})
```

## 외부 의존성

- `golang.org/x/crypto/bcrypt` — 비밀번호 해싱/검증
- `github.com/golang-jwt/jwt/v5` — JWT 서명/검증
- `github.com/gin-gonic/gin` — 쿠키 도우미
- `crypto/rand`, `crypto/sha256`, `encoding/hex`, `encoding/json` (표준 라이브러리)
