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

ssac 런타임을 rule/do 꼴로 포팅한 패키지. TANGL에서 부를 수 있는 함수는 패키지마다 `var Funcs toulmin.Registry`에 있는 것뿐이다(R2). 인자·출력은 `toulmin.InSpec`/`OutSpec`으로 넘기고 함수는 `toulmin.Arg`·`OptArg`·`Specs.Get`으로 읽고 `Specs.Set`으로 쓴다. Usage(YAML `in:`/`out:`, kebab-case 이름 → Go 타입)는 각 `funcs.go`에 있다. `in:`에 이름 대신 `"*": any` 하나만 두면 와일드카드다 — 아무 입력 이름이나 받으므로 tangl은 그 함수의 인자 이름을 대조하지 않는다(`response.JSON`).

| Package | rule | do | Go API |
|---|---|---|---|
| `auth` | `VerifyPassword` | `HashPassword`, `GenerateResetToken`, `NewOpaqueToken`, `IssueToken`, `RefreshToken`, `CreateRefresh`, `VerifyToken`, `Logout`, `RefreshRotate` | `Configure`, `Init`, `RefreshStore`, `NewMemoryRefreshStore`, 쿠키 도우미 |
| `authz` | `Check` | — | `Init`, `Ownerships`, `OwnershipMapping` |
| `cache` | — | `Set`, `Get`, `Delete` | `Init`, `CacheModel`, `NewMemoryCache` |
| `session` | — | `Set`, `Get`, `Delete` | `Init`, `SessionModel`, `NewMemorySession` |
| `client` | — | `Describe` | — |
| `config` | — | — | `Get`, `MustGet` |
| `crypto` | `VerifyOTP` | `Encrypt`, `Decrypt`, `GenerateOTP`, `HashToken` | — |
| `errors` | — | `Response` | `ServiceError`, `New`, `Wrap`, `WithDetails` |
| `file` | — | `Upload`, `Download`, `Delete` | `Init`, `FileModel`, `NewLocalFile`, `NewS3File` |
| `image` | — | `Thumbnail`, `OgImage` | — |
| `mail` | — | `SendEmail`, `SendTemplateEmail` | — |
| `pagination` | — | — | `Page[T]`, `Cursor[T]` |
| `pgtypex` | — | — | `ToPg*`, `FromPg*`, `IsNilPg*`, `UUIDToString` |
| `queue` | — | `Publish` | `Init`, `SetBackend`, `Subscribe`, `Start`, `Close`, `PublishTx` |
| `response` | — | `JSON`, `JSONStatus`, `NoContent`, `Redirect`, `File`, `Cookie`, `ClearCookie`, `Header` | `Value`, `FileData`, `Kind`, `From` |
| `redact` | — | — | `ReplaceAttr`, `DefaultKeys` |
| `storage` | — | `UploadFile`, `DeleteFile`, `PresignURL` | — |
| `text` | — | `GenerateSlug`, `SanitizeHTML`, `TruncateText` | — |
