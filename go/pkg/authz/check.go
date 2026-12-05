//ff:func feature=authz type=rule control=sequence
//ff:what Check — rule: OPA 정책 data.authz.allow 를 평가해 허용이면 +1, 거부·평가 실패면 -1(근거 error)
package authz

import (
	"errors"
	"fmt"
	"os"

	"github.com/open-policy-agent/opa/v1/rego"
	"github.com/open-policy-agent/opa/v1/storage/inmem"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// Check is the authorization rule. It evaluates the OPA query
// data.authz.allow against the policy loaded by Init and returns +1 when the
// policy allows, -1 otherwise. The evidence of a -1 is the error that caused
// it; the evidence of a +1 is nil.
//
// Inputs:
//   - action (string, required) — OPA input.action
//   - resource (string, required) — OPA input.resource
//   - resource-id (string, optional) — OPA input.resource_id
//   - claim (any, optional) — OPA input.claims; json-marshalled by OPA, so a
//     struct with JSON tags controls the rego keys. nil becomes an empty map
//     so rego never observes null.
//   - owners (map[string]map[string]any, optional) — the caller-loaded
//     ownership lookup, injected as data.owners
//     (owners[resource][resourceID] = ownerID). nil becomes an empty map.
//
// The Go context for OPA evaluation is toulmin.GoContext(ctx).
// DISABLE_AUTHZ=1 bypasses the check (+1).
//
// @error 403 — forbidden (denied, not initialized, bad input, or OPA failure)
func Check(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	if os.Getenv("DISABLE_AUTHZ") == "1" {
		return 1, nil
	}
	if globalPolicy == "" {
		return -1, errors.New("authz not initialized")
	}
	action, err := toulmin.Arg[string](ctx, specs, "action")
	if err != nil {
		return -1, err
	}
	resource, err := toulmin.Arg[string](ctx, specs, "resource")
	if err != nil {
		return -1, err
	}
	resourceID, err := toulmin.OptArg[string](ctx, specs, "resource-id")
	if err != nil {
		return -1, err
	}
	owners, err := toulmin.OptArg[map[string]map[string]any](ctx, specs, "owners")
	if err != nil {
		return -1, err
	}
	if owners == nil {
		owners = map[string]map[string]any{}
	}
	claims, _ := specs.Get(ctx, "claim")
	if claims == nil {
		claims = map[string]any{}
	}

	// data.owners is a nested map[resource]map[resourceID]ownerID so rego can
	// dereference data.owners.<resource>[input.resource_id].
	store := inmem.NewFromObject(map[string]any{"owners": owners})
	result, err := rego.New(
		rego.Query("data.authz.allow"),
		rego.Module("policy.rego", globalPolicy),
		rego.Store(store),
		rego.Input(map[string]any{
			"claims":      claims,
			"action":      action,
			"resource":    resource,
			"resource_id": resourceID,
		}),
	).Eval(toulmin.GoContext(ctx))
	if err != nil {
		return -1, fmt.Errorf("OPA eval failed: %w", err)
	}
	if len(result) == 0 {
		return -1, errors.New("forbidden")
	}
	allowed, ok := result[0].Expressions[0].Value.(bool)
	if !ok || !allowed {
		return -1, errors.New("forbidden")
	}
	return 1, nil
}
