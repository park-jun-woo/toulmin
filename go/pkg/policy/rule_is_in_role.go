//ff:func feature=policy type=rule control=sequence
//ff:what IsInRole: user 가 있고 user-role 이 기준 role(RoleSpec 또는 in role)과 같으면 +1
package policy

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// IsInRole is a rule: +1 when the input user is present and user-role equals
// the required role, -1 otherwise. The required role is input role; it is
// also accepted as the typed Spec RoleSpec (TANGL criterion clause or Go
// .With), which is looked up by type among specs and wins over input role.
// user is optional (missing or nil gives -1, evidence nil); user-role and,
// without a RoleSpec, role are required: a missing or mistyped input gives -1
// with the input error as evidence.
func IsInRole(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	user, _ := specs.Get(ctx, "user")
	if user == nil {
		return -1, nil
	}
	userRole, err := toulmin.Arg[string](ctx, specs, "user-role")
	if err != nil {
		return -1, err
	}
	want := ""
	if rs, ok := specs.Find("RoleSpec").(*RoleSpec); ok {
		want = rs.Role
	} else if want, err = toulmin.Arg[string](ctx, specs, "role"); err != nil {
		return -1, err
	}
	if userRole != want {
		return -1, nil
	}
	return 1, nil
}
