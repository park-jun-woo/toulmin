# pkg/

## Core

| Package | Description | Key API |
|---|---|---|
| `toulmin` | Core engine. Defeats graph + h-Categoriser verdict | `NewGraph`, `Evaluate`, `RunCases` |
| `tangl` | TANGEUL v0.3 markdown policy language: parser, validator, effect-summary analyzer, Go codegen, saga runtime | `parser.Parse`, `validate.Validate`, `effects.Closure`, `gen.Generate` |
| `tangeul` | TANGEUL binary SSOT (`.geul` = one GEUL t002 DOC, TOULMIN codec): load/save, AST+prose tiling, surface codecs (encode/decode) — EN + KO audit surfaces over a shared locale-blind span scanner | `tangeul.Load`, `tangeul.Save`, `codec/en.ENCodec`, `codec/ko.KoCodec`, `codec/scan` |

## Domain Frameworks

`toulmin` core 위에 domain-specific Rule 함수 + Spec 타입을 제공하는 프레임워크.

| Package | Domain | Key API | Spec Types |
|---|---|---|---|
| `policy` | 접근 제어 (인증, 인가, IP, Rate limit) | `Guard` (net/http middleware) | `RoleSpec`, `OwnerSpec`, `IPListSpec`, `HeaderSpec` |
| `state` | 상태 전이 (FSM) | `Machine.Can`, `Mermaid()` | `OwnerSpec`, `ExpirySpec` |
| `approve` | 다단계 결재 | `Flow.Evaluate` | `ApproverSpec`, `ThresholdSpec` |
| `price` | 할인 판정 (쿠폰, 멤버십) | `Pricer.Evaluate` | `DiscountSpec`, `MemberSpec`, `BulkOrderSpec` |
| `feature` | 피처 플래그 (롤아웃, 토글) | `Flags.IsEnabled` | `AttributeSpec`, `PercentageSpec`, `RegionSpec` |
| `moderate` | 콘텐츠 모더레이션 (혐오, 스팸) | `Moderator.Review` | `ClassifierSpec`, `TrustScoreSpec`, `MinPostsSpec` |

## Runtime (ported from ssac `pkg/`)

레거시 ssac 런타임에서 복사한 패키지. rule/do 함수 꼴 포팅은 아직 하지 않았다 — 현재 API는 ssac 원래 꼴 그대로다.

| Package | Domain | Key API | Spec Types |
|---|---|---|---|
| `cache` | TTL key-value 캐시 (memory 구현) | `Set`, `Get`, `Delete`, `NewMemoryCache` | — |
| `session` | TTL 세션 저장소 (memory 구현) | `Set`, `Get`, `Delete`, `NewMemorySession` | — |
| `mail` | SMTP 메일 발송 | `SendEmail`, `SendTemplateEmail` | — |
| `config` | 환경변수 설정 읽기 | `Get`, `MustGet` | — |
| `errors` | 서비스 계층 에러 (HTTP status/code) | `ServiceError`, `New`, `Wrap`, `WithDetails` | — |
| `pagination` | offset/cursor 페이지 응답 래퍼 | `Page[T]`, `Cursor[T]` | — |
| `redact` | slog 민감 키 마스킹 | `ReplaceAttr`, `DefaultKeys` | — |
