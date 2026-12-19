package main

import (
	"context"
	ecs "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fakeRPC struct {
	t     *testing.T
	calls int
}

func (f *fakeRPC) Call(r *http.Request, _ *http.Transport) (*http.Response, error) {
	f.calls++
	q := r.URL.Query()
	if r.Header.Get("Authorization") == "" || r.URL.Scheme != "https" || q.Get("RegionId") != "cn-hangzhou" {
		f.t.Fatal("unsigned RPC")
	}
	body := `{"RequestId":"test"}`
	action := q.Get("Action")
	for k, v := range r.Header {
		if strings.EqualFold(k, "x-acs-action") {
			action = v[0]
		}
	}
	switch action {
	case "DescribeSecurityGroups":
		body = `{"RequestId":"test","SecurityGroups":{"SecurityGroup":[{"SecurityGroupId":"sg-test","SecurityGroupName":"test"}]}}`
	case "DescribeSecurityGroupAttribute":
		body = `{"RequestId":"test","SecurityGroupId":"sg-test","Permissions":{"Permission":[{"SourceCidrIp":"203.0.113.26","IpProtocol":"ALL","PortRange":"-1/-1","Policy":"Accept"}]}}`
	case "AuthorizeSecurityGroup":
		if q.Get("Permissions.1.SourceCidrIp") != demoIP+"/32" || q.Get("Permissions.2.PortRange") != "3000/3010" || q.Get("Permissions.1.Description") != "FriGate-test 用户 · #1" || q.Get("ClientToken") != "FriGate-test" {
			f.t.Fatal("incorrect rule")
		}
	case "RevokeSecurityGroup":
		if q.Get("SecurityGroupRuleId.1") != "sgr-test" || q.Get("SourceCidrIp") != "" {
			f.t.Fatal("unsafe deletion")
		}
	default:
		f.t.Fatal("unexpected API")
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
}
func TestECSRequests(t *testing.T) {
	f := &fakeRPC{t: t}
	client, e := ecs.NewClient(&openapi.Config{HttpClient: f, Endpoint: dara.String("ecs.cn-hangzhou.aliyuncs.com"), RegionId: dara.String("cn-hangzhou"), AccessKeyId: dara.String(secret()), AccessKeySecret: dara.String(secret()), SecurityToken: dara.String(secret())})
	if e != nil {
		t.Fatal("client")
	}
	s := sdkReader{client, "cn-hangzhou"}
	ctx := context.Background()
	if list, e := s.groups(ctx); e != nil || len(list) != 1 {
		t.Fatal("groups")
	}
	if rows, err := s.inspect(ctx, "sg-test"); err != nil || len(rows) != 1 || rows[0].Source != demoIP+"/32" {
		t.Fatal("inspect")
	}
	if e = s.add(ctx, job{marker: "FriGate-test 用户 · #1", group: "sg-test", ports: "22,3000-3010", cidr: demoIP + "/32"}); e != nil {
		t.Fatal("add")
	}
	if e = s.remove(ctx, "sg-test", []string{"sgr-test"}); e != nil || f.calls != 4 {
		t.Fatal("remove")
	}
}
