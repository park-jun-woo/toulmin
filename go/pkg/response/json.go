//ff:func feature=response type=util control=iteration dimension=1
//ff:what JSON — do: 인자 객체 전체를 응답 본문 map 으로 만들어 맥락["response"] 에 둔다
package response

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// JSON is the TANGL success-response do:
//
//	{user: 맥락["user"]} 로 `response`.`JSON` 한다
//
// The whole argument object is the response body: each input name is a body
// field and its value (a ctx reference resolved now, or a literal) the field
// value. A ctx reference that is absent becomes nil (JSON null). It stores the
// body as a map[string]any under the reserved ctx key "response" and returns
// nil — it does not stop the workflow. It carries no HTTP status: the host
// (yongol) takes ctx["response"] after the workflow and answers with the
// operation's OpenAPI success status. Outputs, if any, are ignored.
func JSON(ctx toulmin.Context, specs toulmin.Specs) error {
	body := map[string]any{}
	for _, sp := range specs {
		in, ok := sp.(toulmin.InSpec)
		if !ok {
			continue
		}
		body[in.Name], _ = specs.Get(ctx, in.Name)
	}
	ctx.Set("response", body)
	return nil
}
