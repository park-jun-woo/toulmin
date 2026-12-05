# pkg/mail

SMTP 기반 이메일 발송 do 패키지.

## 개요

TANGL 업무가 do로 부르는 `SendEmail`(plain text)과 `SendTemplateEmail`(HTML 템플릿)을
제공한다. Go 표준 `net/smtp`로 PLAIN 인증 후 보낸다. `net/smtp`는 `context.Context`를
받지 않으므로 Go context는 쓰지 않는다. 출력은 없고, 실패하면 error를 돌려주어 업무가 멈춘다.
`Funcs`(funcs.go)가 두 함수를 등록한다.

## TANGL do

꼴은 모두 `func(ctx toulmin.Context, specs toulmin.Specs) error`.

### `SendEmail`

| in | 타입 | 설명 |
|---|---|---|
| host | string | SMTP 호스트 (예: `smtp.gmail.com`) |
| port | int64 | SMTP 포트 (예: 587) |
| username | string | 인증 사용자명 (선택, 없으면 `""`) |
| password | string | 인증 비밀번호 (선택, 없으면 `""`) |
| from | string | 발신자 주소 |
| to | string | 수신자 주소 |
| subject | string | 제목 |
| body | string | 본문 (plain text) |

### `SendTemplateEmail`

| in | 타입 | 설명 |
|---|---|---|
| to | string | 수신자 주소 |
| subject | string | 제목 |
| template-name | string | `html/template` 소스 문자열 |
| data | any | 템플릿에 넘길 데이터(선택, 템플릿 안에서 `.`). 없으면 nil로 실행한다 |

SMTP 설정은 환경변수 `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`,
`SMTP_FROM`에서 읽는다. 템플릿 파싱/실행 실패도 error다.

## 사용 예시

```go
ctx := toulmin.NewContext()
err := mail.SendEmail(ctx, toulmin.Specs{
    toulmin.InSpec{Name: "host", Value: "smtp.gmail.com"},
    toulmin.InSpec{Name: "port", Value: int64(587)},
    toulmin.InSpec{Name: "username", Value: "user@example.com"},
    toulmin.InSpec{Name: "password", Value: os.Getenv("SMTP_PASSWORD")},
    toulmin.InSpec{Name: "from", Value: "noreply@example.com"},
    toulmin.InSpec{Name: "to", Path: []string{"user", "email"}},
    toulmin.InSpec{Name: "subject", Value: "Hello"},
    toulmin.InSpec{Name: "body", Value: "plain text body"},
})

err = mail.SendTemplateEmail(ctx, toulmin.Specs{
    toulmin.InSpec{Name: "to", Value: "recipient@example.com"},
    toulmin.InSpec{Name: "subject", Value: "HTML Mail"},
    toulmin.InSpec{Name: "template-name", Value: "<h1>Hello {{.name}}</h1>"},
    toulmin.InSpec{Name: "data", Value: map[string]any{"name": "Kim"}},
})
```
