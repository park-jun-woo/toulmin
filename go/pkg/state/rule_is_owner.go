//ff:func feature=state type=rule control=sequence
//ff:what IsOwner: user-id 가 resource-owner-id 와 같으면 +1
package state

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// IsOwner is a rule: +1 when user-id equals resource-owner-id, -1 otherwise.
// Both inputs are required: a missing or mistyped input gives -1 with the
// input error as evidence. OwnerSpec carries no criterion, so it is accepted
// but not read.
func IsOwner(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	userID, err := toulmin.Arg[string](ctx, specs, "user-id")
	if err != nil {
		return -1, err
	}
	owner, err := toulmin.Arg[string](ctx, specs, "resource-owner-id")
	if err != nil {
		return -1, err
	}
	if userID != owner {
		return -1, nil
	}
	return 1, nil
}
