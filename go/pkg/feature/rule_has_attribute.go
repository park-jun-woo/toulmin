//ff:func feature=feature type=rule control=sequence
//ff:what HasAttribute — rule: 입력 attributes 의 기준 키 값이 기준 값(AttributeSpec 또는 입력 key·value)과 같으면 +1, 아니면 -1
package feature

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// HasAttribute is a rule: +1 when attributes[key] == value, -1 otherwise.
// key and value come from an *AttributeSpec anywhere in specs (TANGL 기준
// clause or Go .With); without one they are the inputs key and value (also
// accepted as the typed Spec AttributeSpec). A missing or mistyped input is
// -1 with the input error as evidence.
func HasAttribute(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	attrs, err := toulmin.Arg[map[string]any](ctx, specs, "attributes")
	if err != nil {
		return -1, err
	}
	var key string
	var value any
	if as, ok := specOf[*AttributeSpec](specs); ok {
		key, value = as.Key, as.Value
	} else {
		if key, err = toulmin.Arg[string](ctx, specs, "key"); err != nil {
			return -1, err
		}
		if value, err = toulmin.Arg[any](ctx, specs, "value"); err != nil {
			return -1, err
		}
	}
	if attrs[key] != value {
		return -1, nil
	}
	return 1, nil
}
