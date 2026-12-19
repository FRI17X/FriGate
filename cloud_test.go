package main

import (
	"context"
	"errors"

	"net/netip"

	"testing"
)

func TestComparison(t *testing.T) {
	for _, x := range []struct {
		ip                      string
		r                       rule
		exact, overlap, unknown int
	}{
		{demoIP, rule{"tcp", "22/22", demoIP + "/32", "Accept", false}, 1, 0, 0},
		{demoIP, rule{"tcp", "22/22", demoIP + "/32", "Drop", false}, 0, 1, 0},
		{demoIP, rule{"ALL", "-1/-1", "203.0.113.0/24", "Accept", false}, 0, 1, 0},
		{demoIP, rule{"tcp", "1/100", "203.0.113.0/24", "Accept", false}, 0, 1, 0},
		{demoIP, rule{"tcp", "22/22", demoIP + "/32", "Accept", true}, 0, 0, 1},
		{demoIP, rule{"tcp", "443/443", demoIP + "/32", "Accept", false}, 0, 0, 0},
		{"2001:db8::1", rule{"TCP", "22/22", "2001:db8::1/128", "Accept", false}, 1, 0, 0},
	} {
		p := compare([]rule{x.r}, netip.MustParseAddr(x.ip), 22, 60)
		if p.Exact != x.exact || p.Overlap != x.overlap || p.Unknown != x.unknown {
			t.Fatal(p)
		}
	}
}
func TestPages(t *testing.T) {
	next := "second"
	list, e := pages(context.Background(), func(token *string) ([]string, *string, error) {
		if token == nil {
			return []string{"one"}, &next, nil
		}
		return []string{"two"}, nil, nil
	})
	if e != nil || len(list) != 2 {
		t.Fatal(e)
	}
	_, e = pages(context.Background(), func(*string) ([]string, *string, error) { return nil, &next, nil })
	if !errors.Is(e, unavailable) {
		t.Fatal("repeated page must not pass")
	}
}
func TestCloudOptIn(t *testing.T) {
	t.Setenv("FRIGATE_ECS_REGION", "")
	if cloudFromEnv().Source != "sample" {
		t.Fatal("expected local samples")
	}
	t.Setenv("FRIGATE_ECS_REGION", "cn-hangzhou")
	t.Setenv("FRIGATE_STS_TOKEN", "")
	if cloudFromEnv().Reader != nil {
		t.Fatal("incomplete credentials should disable reads")
	}
}

func TestFullRangeCoverage(t *testing.T) {
	ip := netip.MustParseAddr(demoIP)
	public := []rule{{"TCP", "443/443", "0.0.0.0/0", "Accept", false}, {"TCP", "80/80", "0.0.0.0/0", "Accept", false}}
	all := rule{"ALL", "-1/-1", demoIP + "/32", "Accept", false}
	check := func(want bool, extra ...rule) {
		t.Helper()
		p := comparePorts(append(public, extra...), ip, []span{{1, 65535}}, "1-65535", 60)
		if p.covered != want {
			t.Fatal(p)
		}
	}
	check(false)
	check(true, all)
	check(false, all, rule{"TCP", "22/22", demoIP + "/32", "Drop", false})
	check(false, all, rule{"TCP", "22/22", demoIP + "/32", "Accept", true})
	check(true, rule{"TCP", "1/65535", demoIP + "/32", "Accept", false})
	check(true, rule{"TCP", "1/299", demoIP + "/32", "Accept", false}, rule{"TCP", "300/65535", demoIP + "/32", "Accept", false})
}

func TestPartialPublicAccess(t *testing.T) {
	ip := netip.MustParseAddr(demoIP)
	rules := []rule{{"TCP", "80/80", "0.0.0.0/0", "Accept", false}, {"TCP", "443/443", "0.0.0.0/0", "Accept", false}}
	check := func(rows []rule) preview { return comparePorts(rows, ip, []span{{1, 65535}}, "1-65535", 60) }
	if p := check(rules); p.covered || p.conflict || p.Decision != "预计新增 1 条入站规则" {
		t.Fatal(p)
	}
	for _, r := range []rule{{"TCP", "22/22", "0.0.0.0/0", "Drop", false}, {"TCP", "22/22", "0.0.0.0/0", "Accept", true}, {"TCP", "22/22", demoIP + "/32", "Accept", false}} {
		if p := check(append(rules, r)); !p.conflict || p.covered {
			t.Fatal(p)
		}
	}
}
