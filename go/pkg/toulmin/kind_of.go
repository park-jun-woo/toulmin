//ff:func feature=engine type=util control=selection
//ff:what KindOf — classifies fn as a rule, a do, or invalid by its signature
package toulmin

// KindOf reports whether fn is a rule, a do, or neither. The deprecated value
// form func(Context, Specs) (any, error) is KindInvalid.
func KindOf(fn any) FuncKind {
	switch fn.(type) {
	case func(Context, Specs) (float64, any), func(Context, Specs) (bool, any):
		return KindRule
	case func(Context, Specs) error:
		return KindDo
	default:
		return KindInvalid
	}
}
