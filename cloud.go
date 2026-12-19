package main

import (
	"context"

	"errors"
	"net/netip"
	"os"
	"sort"

	"strconv"
	"strings"

	"encoding/json"
	"fmt"
	ecs "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Read operations are shared by preview and reconciliation.
type inventory interface {
	groups(context.Context) ([]group, error)
	rules(context.Context, string) ([]rule, error)
}
type group struct{ ID, Name string }
type rule struct {
	Protocol, Ports, Source, Policy string
	Conditional                     bool
}
type cloudView struct {
	Source, Region string
	Reader         inventory
}
type sdkReader struct {
	client *ecs.Client
	region string
}
type sampleReader struct{}

func (sampleReader) groups(context.Context) ([]group, error) {
	return []group{{"demo-test", "联调环境"}, {"demo-prod", "生产环境"}}, nil
}
func (sampleReader) rules(_ context.Context, id string) ([]rule, error) {
	if id == "demo-test" {
		return []rule{{"tcp", "443/443", demoIP + "/32", "Accept", false}}, nil
	}
	return []rule{}, nil
}

var unavailable = errors.New("cloud inventory incomplete")

func cloudFromEnv() cloudView {
	region := strings.TrimSpace(os.Getenv("FRIGATE_ECS_REGION"))
	if region == "" {
		return cloudView{"sample", "示例地域", sampleReader{}}
	}
	return connection{Mode: "sts", Region: region, ID: os.Getenv("FRIGATE_STS_ID"), Secret: os.Getenv("FRIGATE_STS_SECRET"), Token: os.Getenv("FRIGATE_STS_TOKEN")}.view()
}
func pages[T any](ctx context.Context, fetch func(*string) ([]T, *string, error)) ([]T, error) {
	var token *string
	result := []T{}
	seen := map[string]bool{}
	for i := 0; i < 30; i++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		batch, next, err := fetch(token)
		if err != nil {
			return nil, err
		}
		result = append(result, batch...)
		if next == nil || *next == "" {
			return result, nil
		}
		if seen[*next] {
			return nil, unavailable
		}
		seen[*next] = true
		token = next
	}
	return nil, unavailable
}
func val(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

type observed struct {
	rule
	id, marker string
}
type response struct {
	RequestId, NextToken, SecurityGroupId string
	SecurityGroups                        struct {
		SecurityGroup []struct{ SecurityGroupId, SecurityGroupName string }
	}
	Permissions struct {
		Permission []struct {
			Direction, IpProtocol, PortRange, SourceCidrIp, Ipv6SourceCidrIp, Policy, PortRangeListId, SourcePrefixListId, SourceGroupId, SourcePortRange, SecurityGroupRuleId, Description string
		}
	}
}

func (s sdkReader) call(ctx context.Context, action string, q map[string]string) (response, error) {
	var out response
	if ctx.Err() != nil {
		return out, unavailable
	}
	args := map[string]interface{}{"RegionId": s.region}
	for k, v := range q {
		if v != "" {
			args[k] = v
		}
	}
	params := &openapi.Params{Action: &action, Version: dara.String("2014-05-26"), Protocol: dara.String("HTTPS"), Pathname: dara.String("/"), Method: dara.String("POST"), AuthType: dara.String("AK"), Style: dara.String("RPC"), ReqBodyType: dara.String("formData"), BodyType: dara.String("json")}
	res, e := s.client.CallApi(params, &openapi.OpenApiRequest{Query: openapi.Query(args)}, &dara.RuntimeOptions{})
	if e != nil {
		return out, unavailable
	}
	b, e := json.Marshal(res["body"])
	if e != nil || json.Unmarshal(b, &out) != nil || out.RequestId == "" {
		return out, unavailable
	}
	return out, nil
}
func (s sdkReader) groups(ctx context.Context) ([]group, error) {
	return pages(ctx, func(t *string) ([]group, *string, error) {
		r, e := s.call(ctx, "DescribeSecurityGroups", map[string]string{"MaxResults": "100", "NextToken": val(t)})
		if e != nil || r.SecurityGroups.SecurityGroup == nil {
			return nil, nil, unavailable
		}
		out := []group{}
		for _, g := range r.SecurityGroups.SecurityGroup {
			if g.SecurityGroupId == "" {
				return nil, nil, unavailable
			}
			out = append(out, group{g.SecurityGroupId, g.SecurityGroupName})
		}
		return out, &r.NextToken, nil
	})
}
func (s sdkReader) rules(ctx context.Context, id string) ([]rule, error) {
	items, e := s.inspect(ctx, id)
	var out []rule
	for _, r := range items {
		out = append(out, r.rule)
	}
	return out, e
}
func (s sdkReader) inspect(ctx context.Context, id string) ([]observed, error) {
	return pages(ctx, func(t *string) ([]observed, *string, error) {
		r, e := s.call(ctx, "DescribeSecurityGroupAttribute", map[string]string{"SecurityGroupId": id, "Direction": "ingress", "MaxResults": "100", "NextToken": val(t)})
		if e != nil || r.SecurityGroupId != id || r.Permissions.Permission == nil {
			return nil, nil, unavailable
		}
		var out []observed
		for _, p := range r.Permissions.Permission {
			if p.Direction == "egress" {
				continue
			}
			source := p.SourceCidrIp
			if source == "" {
				source = p.Ipv6SourceCidrIp
			}
			if ip, err := netip.ParseAddr(source); err == nil && ip.Zone() == "" {
				source = netip.PrefixFrom(ip, ip.BitLen()).String()
			}
			cond := p.PortRangeListId != "" || p.SourcePrefixListId != "" || p.SourceGroupId != "" || (p.SourcePortRange != "" && p.SourcePortRange != "-1/-1")
			out = append(out, observed{rule{p.IpProtocol, p.PortRange, source, p.Policy, cond}, p.SecurityGroupRuleId, p.Description})
		}
		return out, &r.NextToken, nil
	})
}
func (s sdkReader) add(ctx context.Context, j job) error {
	token, _, _ := strings.Cut(j.marker, " ")
	args := map[string]string{"SecurityGroupId": j.group, "ClientToken": token}
	for i, port := range j.ranges() {
		k := fmt.Sprintf("Permissions.%d.", i+1)
		args[k+"IpProtocol"] = "tcp"
		args[k+"PortRange"] = port
		if strings.Contains(j.cidr, ":") {
			args[k+"Ipv6SourceCidrIp"] = j.cidr
		} else {
			args[k+"SourceCidrIp"] = j.cidr
		}
		args[k+"Policy"] = "accept"
		args[k+"Priority"] = "100"
		args[k+"Description"] = j.marker
	}
	_, e := s.call(ctx, "AuthorizeSecurityGroup", args)
	return e
}
func (s sdkReader) remove(ctx context.Context, group string, ids []string) error {
	if len(ids) == 0 {
		return invalid
	}
	args := map[string]string{"SecurityGroupId": group}
	for i, id := range ids {
		args[fmt.Sprintf("SecurityGroupRuleId.%d", i+1)] = id
	}
	_, e := s.call(ctx, "RevokeSecurityGroup", args)
	return e
}

type preview struct {
	conflict                                         bool
	covered                                          bool
	Source, Region, CIDR, Decision, Ports            string
	Port, Minutes, Existing, Exact, Overlap, Unknown int
}

func compare(rules []rule, ip netip.Addr, port, minutes int) preview {
	return comparePorts(rules, ip, []span{{port, port}}, strconv.Itoa(port), minutes)
}
func comparePorts(rules []rule, ip netip.Addr, parts []span, ports string, minutes int) preview {
	p := preview{Ports: ports, CIDR: netip.PrefixFrom(ip, ip.BitLen()).String(), Port: parts[0].lo, Minutes: minutes, Existing: len(rules)}
	matched := map[span]bool{}
	var allowed []span
	blocked := false
	for _, r := range rules {
		proto := strings.ToLower(r.Protocol)
		if proto != "" && proto != "tcp" && proto != "all" {
			continue
		}
		src, e := netip.ParsePrefix(r.Source)
		if e == nil && !src.Contains(ip) {
			continue
		}
		a, b, ok := strings.Cut(r.Ports, "/")
		lo, e1 := strconv.Atoi(a)
		hi, e2 := strconv.Atoi(b)
		if !ok || e1 != nil || e2 != nil || lo > hi {
			p.Unknown++
			continue
		}
		if r.Ports != "-1/-1" && (lo < 1 || hi > 65535) {
			p.Unknown++
			continue
		}
		for _, part := range parts {
			if r.Ports != "-1/-1" && (lo > part.hi || hi < part.lo) {
				continue
			}
			if e != nil || r.Conditional || proto == "" {
				p.Unknown++
				break
			}
			// A broader source allow cannot collide with a new host-only rule.
			if src.Bits() == ip.BitLen() {
				p.conflict = true
			}
			if !strings.EqualFold(r.Policy, "accept") {
				blocked = true
			} else if r.Ports == "-1/-1" {
				allowed = append(allowed, span{1, 65535})
			} else {
				allowed = append(allowed, span{lo, hi})
			}
			if proto == "tcp" && strings.EqualFold(r.Policy, "accept") && lo == part.lo && hi == part.hi && src.Bits() == ip.BitLen() {
				matched[part] = true
				p.Exact++
			} else {
				p.Overlap++
			}
			break
		}
	}
	p.conflict = p.conflict || blocked || p.Unknown > 0
	p.covered = !blocked && p.Unknown == 0 && coversPorts(allowed, parts)
	switch {
	case p.covered && p.Overlap > 0:
		p.Decision = "已有允许规则覆盖全部端口"
	case p.Unknown > 0 || blocked || (p.conflict && p.Overlap > 0):
		p.Decision = "需人工核对"
	case len(matched) == len(parts):
		p.Decision = "已有相同允许规则"
	default:
		p.Decision = "预计新增 " + strconv.Itoa(len(parts)-len(matched)) + " 条入站规则"
	}
	return p
}

// Requests are sorted and merged by parsePorts.
func coversPorts(allowed, requested []span) bool {
	sort.Slice(allowed, func(i, j int) bool { return allowed[i].lo < allowed[j].lo })
	end, i := 0, 0
	for _, part := range requested {
		end = max(end, part.lo-1)
		for end < part.hi {
			if i >= len(allowed) || allowed[i].lo > end+1 {
				return false
			}
			end = max(end, allowed[i].hi)
			i++
		}
	}
	return len(requested) > 0
}
