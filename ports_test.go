package main

import (
	"net/netip"
	"strings"
	"testing"
)

func TestPortGroups(t *testing.T) {
	for _, bad := range []string{"", "-1", "0", "65536", "10-2", "22-", "1-2-3", "1,,2", "1.5", "22,", "8080/8081", strings.Repeat("1,", 32) + "2"} {
		if _, _, e := parsePorts(bad); e == nil {
			t.Error("accepted", bad)
		}
	}
	parts, s, e := parsePorts("65535， 22, 3000 - 3010,3001,3011, 1")
	if e != nil || s != "1, 22, 3000-3011, 65535" {
		t.Fatal(s, e)
	}
	ip := netip.MustParseAddr(demoIP)
	rules := []rule{{"tcp", "3000/3011", demoIP + "/32", "Accept", false}, {"tcp", "3012/3030", demoIP + "/32", "Accept", false}}
	p := comparePorts(rules, ip, parts, s, 60)
	if p.Exact != 1 || p.Decision != "预计新增 3 条入站规则" {
		t.Fatal(p)
	}
	rules[1].Ports = "3011/3020"
	if comparePorts(rules, ip, parts, s, 60).Overlap != 1 {
		t.Fatal("endpoint overlap")
	}
}
