//ff:func feature=policy type=rule control=sequence
//ff:what IsOwner: user 가 있고 user-id 가 resource-owner 와 같으면 +1
package policy

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// IsOwner is a rule: +1 when the input user is present and user-id equals
// resource-owner, -1 otherwise. user is optional (missing or nil gives -1,
// evidence nil); user-id and resource-owner are required: a missing or
// mistyped input gives -1 with the input error as evidence. OwnerSpec carries
// no criterion, so it is accepted but not read.
func IsOwner(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	user, _ := specs.Get(ctx, "user")
	if user == nil {
		return -1, nil
	}
	userID, err := toulmin.Arg[string](ctx, specs, "user-id")
	if err != nil {
		return -1, err
	}
	owner, err := toulmin.Arg[string](ctx, specs, "resource-owner")
	if err != nil {
		return -1, err
	}
	if userID != owner {
		return -1, nil
	}
	return 1, nil
}
