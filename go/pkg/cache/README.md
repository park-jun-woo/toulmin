# pkg/cache

TTL 기반 키-값 캐시 — 성능을 위한 휘발성 데이터 저장.

## 개요

`pkg/cache`는 TANGL 업무가 do로 부르는 `Set`·`Get`·`Delete`와, 그 뒤의 저장소 계약
`CacheModel`을 제공한다. 값은 모델이 JSON으로 직렬화해 문자열로 저장/반환한다.
서비스 부팅 시 `cache.Init(model)`로 기본 모델을 주입하면 do 함수들이 그 모델을 쓴다.

## 모델/인터페이스 (Go API)

`CacheModel` (cache_model.go)

| 메서드 | 시그니처 | 설명 |
|---|---|---|
| Set | `Set(ctx context.Context, key string, value any, ttl time.Duration) error` | JSON 직렬화 후 저장. 기존 키는 덮어쓰기 |
| Get | `Get(ctx context.Context, key string) (string, error)` | 만료 전이면 JSON 문자열, 미존재/만료면 `""` |
| Delete | `Delete(ctx context.Context, key string) error` | 키 제거 (없어도 에러 없음) |

- `Init(model CacheModel)` — 패키지 기본 모델 주입 (default_model.go). do 함수를 부르기 전에 한 번 호출한다.
- `NewMemoryCache() CacheModel` — in-process 맵 + `sync.RWMutex`. `Get` 때 만료를 비교하는 lazy expiration, 재시작 시 소멸. 개발/시험·단일 인스턴스용.
- PostgreSQL 구현은 이 패키지에 없다. `interface.yaml`(포트·canonical DDL/쿼리)로부터 yongol이 생성한다.

## TANGL do

| 함수 | in | out | 동작 |
|---|---|---|---|
| `Set` | `key: string`, `value: string`, `ttl: int64` | — | `ttl`초 동안 저장 |
| `Get` | `key: string` | `value: string` | 저장된 JSON 문자열. 미존재/만료 → `""`, error 없음 |
| `Delete` | `key: string` | — | 키 제거. 없어도 성공 |

꼴은 모두 `func(ctx toulmin.Context, specs toulmin.Specs) error`. 입력이 없거나 타입이
틀리면, 또는 모델이 실패하면 error를 돌려주어 업무가 멈춘다. `Init` 전에(또는 `Init(nil)` 뒤에)
부르면 panic 대신 error `"cache: model not configured (call cache.Init first)"`를 돌려준다. Go `context.Context`는
`toulmin.GoContext(ctx)`로 모델에 넘긴다. `Funcs`(funcs.go)가 세 함수를 등록한다.

## 사용 예시

```go
cache.Init(cache.NewMemoryCache())

ctx := toulmin.NewContext()
err := cache.Set(ctx, toulmin.Specs{
    toulmin.InSpec{Name: "key", Value: "user:42"},
    toulmin.InSpec{Name: "value", Value: body},
    toulmin.InSpec{Name: "ttl", Value: int64(600)},
})
err = cache.Get(ctx, toulmin.Specs{
    toulmin.InSpec{Name: "key", Value: "user:42"},
    toulmin.OutSpec{Name: "value", Path: []string{"cached"}},
})
cached, _ := ctx.Get("cached") // JSON 문자열, 없으면 ""
err = cache.Delete(ctx, toulmin.Specs{toulmin.InSpec{Name: "key", Value: "user:42"}})
```
