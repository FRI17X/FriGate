package main

import "testing"

func TestAdminBoundary(t *testing.T) {
	a := testApp(t)
	for _, path := range []string{"state", "admin/state", "admin/cloud/connection", "admin/cloud/groups", "admin/passes"} {
		call(t, a, path, nil, "", 401)
	}
	for _, path := range []string{"admin/cloud/target", "admin/change", "admin/cloud/connection", "change", "admin/passes"} {
		call(t, a, path, object{}, "", 401)
	}
	call(t, a, "admin/cloud/target", object{"Group": "demo-test", "Region": "示例地域"}, "admin", 400)
	call(t, a, "admin/cloud/connection", object{"Mode": "sts", "Region": "cn-hangzhou"}, "admin", 400)
}
