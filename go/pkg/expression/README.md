# pkg/expression

TANGL 조건식 규칙(`<조건> `이름` 이다`)이 하던 원자 판정을 rule 함수로 옮긴 패키지 (tangl `pkg/eval` 조건식 평가기·`pkg/gen` `tanglCompareVal`에서 옮김).

## 개요

판정은 세 층으로 나뉜다. 원자 판정은 이 패키지의 rule이, 조합(그리고·또는·부정·근거·반박·예외)은 사안이, 결론은 evaluate가 맡는다. 그래서 논리(`그리고`·`또는`·`다음 중`)는 함수가 없고, 경로 사슬(`` `a` 의 `b` ``)은 인자의 맥락 참조(`맥락[…]` → `toulmin.CtxRef`)가 대신한다.

의미는 tangl의 지금 구현과 같다.

- 양쪽을 `fmt.Sprintf("%v", …)` 문자열로 바꿔 비교한다. 그래서 `int64(5)`는 `"5"`와 같고, `true`는 `"true"`와 같다.
- 크기 비교는 양쪽 `%v` 꼴을 `float64`로 읽는다. 어느 한쪽이라도 숫자로 읽히지 않으면 성립하지 않는다.
- `IsIn`은 `list`가 배열이면 원소와 비교한다. `[]any`(TANGL 배열 리터럴)는 원소마다 `Equals`와 같은 규칙(`%v` 꼴이 같음 — `int64(2)`는 `["2"]` 안에 있다)으로, `[]string`은 `value`의 `%v` 꼴과 exact match한다. `StringList()`를 가진 값(`toulmin.StringListSpec`)도 원소와 exact match(대소문자·공백 구분, 쉼표도 데이터)한다. 그 밖이면 `list`의 `%v` 꼴을 쉼표로 나눠 앞뒤 공백을 떼고 비교한다.
- 부정형(`Not…`, `IsNot…`)은 tangl의 `not`처럼 긍정형의 결과를 뒤집는다. `IsNotEmpty`만 tangl의 기본 연산자 `is not empty`이고 결과는 `IsEmpty`의 반대와 같다.

| 함수 | tangl 조건 (영어 / 한국어) | in |
|---|---|---|
| `IsEmpty` | `is empty` / `비어 있으면` | `value: any` |
| `IsNotEmpty` | `is not empty` / `비어 있지 않으면` | `value: any` |
| `Equals` | `equals` / `와 같으면` | `value: any`, `target: any` |
| `NotEquals` | `not … equals` / `같지 않으면` | `value: any`, `target: any` |
| `IsIn` | `is in` / `중 하나면` | `value: any`, `list: any` |
| `IsNotIn` | `not … is in` / `중 하나가 아니면` | `value: any`, `list: any` |
| `IsGreaterThan` | `is greater than` / `보다 크면` | `value: any`, `target: any` |
| `IsNotGreaterThan` | `not … is greater than` / `보다 크지 않으면` | `value: any`, `target: any` |
| `IsLessThan` | `is less than` / `보다 작으면` | `value: any`, `target: any` |
| `IsNotLessThan` | `not … is less than` / `보다 작지 않으면` | `value: any`, `target: any` |
| `IsAtLeast` | `is at least` / `이상이면` | `value: any`, `target: any` |
| `IsNotAtLeast` | `not … is at least` / `이상이 아니면` | `value: any`, `target: any` |
| `IsAtMost` | `is at most` / `이하면` | `value: any`, `target: any` |
| `IsNotAtMost` | `not … is at most` / `이하가 아니면` | `value: any`, `target: any` |
| `IsTrue` | `` `x` `` (= `equals true`) / `` `x` 이면 `` | `value: any` |
| `IsNotTrue` | `` not `x` `` / `` `x` 이 아니고 `` | `value: any` |

모두 `func(ctx toulmin.Context, specs toulmin.Specs) (float64, any)`(rule)이고 `+1`(성립) 또는 `-1`(불성립)만 돌려준다. 근거는 tangl 조건식의 witness와 같은 `toulmin.Fact{Where: "value", Expected: "<연산자> <우변>", Actual: <value 또는 nil>}`이다. 부정형도 근거를 뒤집지 않는다(tangl `not`과 같다).

## 입력 빠짐과 타입

- `value`가 없으면(InSpec이 없거나 맥락 경로가 없으면, `toulmin.Arg`가 오류) tangl의 "값 없음"과 같다. `IsEmpty`만 성립하고 다른 긍정형은 모두 불성립이다. 부정형은 그 반대라서 성립한다.
- `target`·`list`가 없으면 `nil`로 읽는다(`toulmin.OptArg`). tangl도 우변이 풀렸는지 보지 않고 값만 쓴다.
- 입력은 모두 `any`로 받으므로 타입 오류는 없다. 타입이 다른 값은 `%v` 꼴로 비교된다.
- `CtxRef`가 가리키는 맥락 키가 없으면 `nil`로 풀린다(입력은 있음). `nil`은 비어 있고, `%v` 꼴은 `<nil>`이다.

## 사용 예시

```markdown
- `신용 충분` 은 {value: 맥락["user"]["credit"], target: 650} 을 기준으로 하는 `expression`.`IsAtLeast` 쓰는 규칙이다
```

```go
verdict, evidence := expression.IsIn(ctx, toulmin.Specs{
    toulmin.InSpec{Name: "value", Path: []string{"user", "grade"}},
    toulmin.InSpec{Name: "list", Value: toulmin.NewStringListSpec("grades", []string{"VIP", "GOLD"})},
})
// verdict == 1 → 성립, -1 → 불성립; evidence는 toulmin.Fact
```

## 외부 의존성

- `fmt`, `strconv`, `strings` (표준 라이브러리)
