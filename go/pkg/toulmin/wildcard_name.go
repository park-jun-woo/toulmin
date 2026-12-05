//ff:type feature=engine type=model
//ff:what wildcardName — the usage `in:` name "*" that accepts any input name
package toulmin

// wildcardName is the `in:` name meaning "any input name" (Usage `"*": T`):
// the function reads whatever named inputs the call site passes, each of type
// T. It must be quoted in YAML and be the only `in:` entry.
const wildcardName = "*"
