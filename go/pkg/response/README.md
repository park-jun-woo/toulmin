# pkg/response

TANGL 업무의 성공 응답 do. 레거시 yongol `@response { user: user }`와 1:1로 대응한다.

## 함수 (`Funcs`)

| 함수 | 꼴 | in | out |
|---|---|---|---|
| `JSON` | do | `"*": any` (와일드카드 — 아무 이름이나) | — |

```markdown
5. {user: 맥락["user"], access_token: 맥락["token"]["access"]} 로 `response`.`JSON` 한다
```

- **인자 객체 전체가 응답 본문이다.** 인자 이름이 그대로 응답 필드 이름이고 값이 필드 값이다. 이름은 op마다 다르므로 Usage `in:`은 와일드카드 `"*": any`이고, tangl `CheckFuncs`는 이 함수의 인자 이름을 대조하지 않는다(do 종류 검사는 한다).
- 맥락 참조는 실행 순간 `Specs.Get`으로 읽는다. 맥락에 없는 경로는 `nil`(JSON `null`)이다. 출력 블록을 주어도 무시한다.
- 본문은 `map[string]any`로 **예약 맥락 키 `"response"`**에 둔다(`ctx.Set("response", body)`). 인자가 없으면 빈 map이다.
- 업무를 멈추지 않는다(늘 `nil`). 같은 업무에서 다시 부르면 나중 본문이 앞 본문을 덮는다.
- HTTP 상태 번호는 담지 않는다. 호스트(yongol)가 업무 실행 뒤 `맥락["response"]`를 꺼내 그 op의 OpenAPI 성공 응답 상태로 답한다. 거절(4xx 등)은 `errors.Response`가 맡는다.
