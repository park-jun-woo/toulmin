# pkg/

## 함수 규격

이 아래 모든 패키지의 rule·do 함수는 이 규격을 따른다. 새 함수도 같다.

| 종류 | 시그니처 | 하는 일 |
|---|---|---|
| rule | `func(ctx toulmin.Context, specs toulmin.Specs) (float64, any)` | 판정만 한다. 맥락을 읽기만 하고 쓰지 않는다. 판정값은 [-1, 1](양수 = 성립), 둘째 값은 근거(evidence) |
| do | `func(ctx toulmin.Context, specs toulmin.Specs) error` | 실행한다. 선언한 출력만 맥락에 쓴다. 실패는 `error`(HTTP 의미가 있으면 `errors.ServiceError`) |

- **입력**: 필수는 `toulmin.Arg[T](ctx, specs, "이름")`, 선택은 `toulmin.OptArg[T]`. 값은 `InSpec{Name, Value}`로 오고, 맥락 참조(`InSpec{Path}`, 값 안 어디든 `toulmin.CtxRef{Path}`)는 읽는 시점에 풀린다.
- **출력**: `specs.Set(ctx, "이름", v)`. 실제 맥락 경로는 호출하는 쪽의 `OutSpec{Name, Path}`가 정한다.
- **맥락 키를 하드코딩하지 않는다.** 모든 입출력은 specs로 받는다. 예외는 `response` 패키지 함수가 `"response"`(`response.CtxKey`)에 쓰는 것뿐이다.
- **등록**: 패키지마다 `var Funcs = toulmin.Registry{"F": {Fn: F, Usage: …}}` 하나(R1·R3). export한 rule·do는 모두 `Funcs`에 있어야 하고, `Funcs`에 있는 것만 TANGL에서 부를 수 있다(R2, `Registry.Check`가 검사).
- **Usage**: YAML `in:`/`out:`에 이름 → Go 타입. 이름은 소문자 kebab-case(`password-hash`). `in:`에 `"*": any`(`toulmin.WildcardName`) 하나만 두면 아무 입력 이름이나 받는다.
- **값 반환 함수 `(any, error)`는 쓰지 않는다.** 결과는 do의 출력으로 낸다. rule의 `(bool, any)` 꼴은 레거시 호환으로만 받는다(±1로 바뀜).

## Core

| Package | Description | Key API |
|---|---|---|
| `toulmin` | Core engine. Defeats graph + h-Categoriser verdict | `NewGraph`, `Evaluate`, `RunCases` |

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
| `expression` | `IsEmpty`, `IsNotEmpty`, `Equals`, `NotEquals`, `IsIn`, `IsNotIn`, `IsGreaterThan`, `IsNotGreaterThan`, `IsLessThan`, `IsNotLessThan`, `IsAtLeast`, `IsNotAtLeast`, `IsAtMost`, `IsNotAtMost`, `IsTrue`, `IsNotTrue` | — | — |
| `errors` | — | `Response` | `ServiceError`, `New`, `Wrap`, `WithDetails` |
| `file` | — | `Upload`, `Download`, `Delete` | `Init`, `FileModel`, `NewLocalFile`, `NewS3File` |
| `image` | — | `Thumbnail`, `OgImage` | — |
| `mail` | — | `SendEmail`, `SendTemplateEmail` | — |
| `pagination` | — | — | `Page[T]`, `Cursor[T]` |
| `pgtypex` | — | — | `ToPg*`, `FromPg*`, `IsNilPg*`, `UUIDToString` |
| `queue` | — | `Publish` | `Init`, `SetBackend`, `Subscribe`, `Start`, `Close`, `PublishTx`, `WithTx` |
| `response` | — | `JSON`, `JSONStatus`, `NoContent`, `Redirect`, `File`, `Cookie`, `ClearCookie`, `Header` | `Value`, `FileData`, `Kind`, `From` |
| `redact` | — | — | `ReplaceAttr`, `DefaultKeys` |
| `storage` | — | `UploadFile`, `DeleteFile`, `PresignURL` | — |
| `text` | — | `GenerateSlug`, `SanitizeHTML`, `TruncateText` | — |
