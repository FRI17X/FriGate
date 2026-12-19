package main

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

type mockCloud struct {
	sampleReader
	rows []observed
	fail bool
}

func (m *mockCloud) inspect(context.Context, string) ([]observed, error) { return m.rows, nil }
func (m *mockCloud) add(_ context.Context, j job) error {
	for i, p := range j.ranges() {
		m.rows = append(m.rows, observed{rule{"tcp", p, j.cidr, "Accept", false}, fmt.Sprint(i), j.marker})
	}
	return nil
}
func (m *mockCloud) remove(_ context.Context, _ string, ids []string) error {
	if m.fail {
		return unavailable
	}
	for _, id := range ids {
		for i, v := range m.rows {
			if v.id == id {
				m.rows = append(m.rows[:i], m.rows[i+1:]...)
				break
			}
		}
	}
	return nil
}
func TestCloudLifecycle(t *testing.T) {
	a := testApp(t)
	m := &mockCloud{rows: []observed{{rule{"tcp", "443/443", demoIP + "/32", "Accept", false}, "other", "existing"}}}
	a.cloud = cloudView{"readonly", "cn-hangzhou", m}
	a.Resources = []resource{{1, "test", "22, 3000-3002"}}
	call(t, a, "admin/cloud/target", object{"Group": "demo-test", "Region": "cn-hangzhou"}, "admin", 204)
	q := object{"Action": "create", "Name": "demo", "RID": 1, "Minutes": 1, "Region": a.Region, "Group": a.Group}
	token := bind(t, a, call(t, a, "admin/passes", q, "admin", 200)["code"].(string))
	call(t, a, "change", object{"Action": "apply", "ID": 1, "Minutes": 1, "CIDR": "0.0.0.0/0"}, token, 200)
	a.tick()
	if len(m.rows) != 3 || m.rows[1].Source != demoIP+"/32" || a.Grants[0].Phase != "checking" {
		t.Fatal("add")
	}
	b, e := load(a.file)
	if e != nil {
		t.Fatal(e)
	}
	b.cloud = a.cloud
	b.Grants[0].Retry = 0
	b.tick()
	if b.Grants[0].Phase != "ready" {
		t.Fatal("verification")
	}
	b.Grants[0].Expires = time.Now().Unix()
	m.fail = true
	b.tick()
	if b.Grants[0].Phase != "rollback" {
		t.Fatal("retry")
	}
	m.fail = false
	b.Grants[0].Retry = 0
	b.tick()
	b.Grants[0].Retry = 0
	b.tick()
	if len(m.rows) != 1 || m.rows[0].id != "other" || b.Grants[0].Phase != "removed" {
		t.Fatal("cleanup")
	}
}
func TestMoveAndDelete(t *testing.T) {
	a := testApp(t)
	m := &mockCloud{}
	a.cloud = cloudView{"readonly", "cn-hangzhou", m}
	a.Group = "demo-test"
	a.Region = a.cloud.Region
	a.Resources = []resource{{1, "test", "22"}}
	q := object{"Action": "create", "Name": "demo", "RID": 1, "Minutes": 60, "Region": a.Region, "Group": a.Group}
	token := bind(t, a, call(t, a, "admin/passes", q, "admin", 200)["code"].(string))
	req := object{"Action": "apply", "ID": 1, "Minutes": 60}
	call(t, a, "change", req, token, 200)
	tick := func() { a.Grants[0].Retry = 0; a.tick() }
	tick()
	tick()
	exp := a.Grants[0].Expires
	a.ipLookup = func(context.Context) (string, error) { return "198.51.100.12", nil }
	req["Action"] = "update"
	call(t, a, "change", req, token, 200)
	call(t, a, "change", req, token, 200)
	tick()
	if len(m.rows) != 0 {
		t.Fatal("old rule remains")
	}
	tick()
	tick()
	tick()
	if len(m.rows) != 1 || m.rows[0].Source != "198.51.100.12/32" || a.Grants[0].Expires != exp || a.Grants[0].Phase != "ready" {
		t.Fatal("move failed")
	}
	call(t, a, "admin/change", object{"Action": "delete", "Item": resource{ID: 1}}, "admin", 200)
	call(t, a, "state", nil, token, 401)
	tick()
	tick()
	if len(m.rows) != 0 || !a.Deleted[1] {
		t.Fatal("deletion failed")
	}
	call(t, a, "admin/passes", q, "admin", 409)
	if _, err := load(a.file); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteActivePass(t *testing.T) {
	a := testApp(t)
	m := &mockCloud{}
	a.cloud = cloudView{"readonly", "cn-hangzhou", m}
	a.Resources = []resource{{1, "test", "22"}}
	call(t, a, "admin/cloud/target", object{"Group": "demo-test", "Region": "cn-hangzhou"}, "admin", 204)
	q := object{"Action": "create", "Name": "测试用户", "RID": 1, "Minutes": 37, "Region": a.Region, "Group": a.Group}
	token := bind(t, a, call(t, a, "admin/passes", q, "admin", 200)["code"].(string))
	call(t, a, "change", object{"Action": "apply", "ID": 1, "Minutes": 37}, token, 200)
	a.tick()
	if len(m.rows) != 1 || !strings.HasPrefix(m.rows[0].marker, "FriGate-") || strings.Contains(m.rows[0].marker, "测试用户") {
		t.Fatal("expected anonymous rule marker")
	}
	call(t, a, "admin/passes", object{"Action": "delete", "ID": 1}, "admin", 200)
	call(t, a, "state", nil, token, 401)
	b, err := load(a.file)
	if err != nil || !b.Passes[0].Deleted || b.Grants[0].Status != "revoked" {
		t.Fatal("delete")
	}
	b.cloud = a.cloud
	b.Grants[0].Retry = 0
	b.tick()
	if len(m.rows) != 0 {
		t.Fatal("rule left behind")
	}
	call(t, a, "admin/passes", object{"Action": "rebind", "ID": 1}, "admin", 409)
}
