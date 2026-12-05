//ff:func feature=mail type=util control=sequence
//ff:what SendTemplateEmail — do: renders an html/template source and sends it as HTML email (SMTP_* env)
package mail

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"os"
	"strconv"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// @func sendTemplateEmail
// @description Go 템플릿으로 HTML 이메일을 발송한다

// SendTemplateEmail is a do: it parses template-name as an html/template
// source, executes it with nil data and sends the result as an HTML email.
// The SMTP server comes from the environment (SMTP_HOST, SMTP_PORT,
// SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM). Inputs: to, subject,
// template-name. It has no outputs; a missing or mistyped input, a template
// error or an SMTP failure is returned as an error.
func SendTemplateEmail(ctx toulmin.Context, specs toulmin.Specs) error {
	to, err := toulmin.Arg[string](ctx, specs, "to")
	if err != nil {
		return err
	}
	subject, err := toulmin.Arg[string](ctx, specs, "subject")
	if err != nil {
		return err
	}
	templateName, err := toulmin.Arg[string](ctx, specs, "template-name")
	if err != nil {
		return err
	}
	host := os.Getenv("SMTP_HOST")
	port, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))
	from := os.Getenv("SMTP_FROM")

	tmpl, err := template.New("email").Parse(templateName)
	if err != nil {
		return err
	}
	var body bytes.Buffer
	if err := tmpl.Execute(&body, nil); err != nil {
		return err
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s",
		from, to, subject, body.String())
	auth := smtp.PlainAuth("", os.Getenv("SMTP_USERNAME"), os.Getenv("SMTP_PASSWORD"), host)
	addr := fmt.Sprintf("%s:%d", host, port)
	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg))
}
