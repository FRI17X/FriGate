package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

func validMinutes(m int) bool { return m >= 1 && m <= 7*24*60 }

type job struct {
	id                                                int
	group, region, marker, cidr, ports, phase, status string
	expires                                           int64
}

func (j job) ranges() []string {
	parts, _, e := parsePorts(j.ports)
	if e != nil {
		return nil
	}
	var out []string
	for _, p := range parts {
		out = append(out, fmt.Sprintf("%d/%d", p.lo, p.hi))
	}
	return out
}

type writer interface {
	inspect(context.Context, string) ([]observed, error)
	add(context.Context, job) error
	remove(context.Context, string, []string) error
}

// Only local requests are supported. Never accept a caller-supplied source CIDR.
func publicIP(ctx context.Context) (string, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", "https://api.ipify.org", nil)
	if e != nil {
		return "", unavailable
	}
	client := http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return unavailable }}
	res, e := client.Do(req)
	if e != nil {
		return "", unavailable
	}
	defer res.Body.Close()
	b, e := io.ReadAll(io.LimitReader(res.Body, 64))
	ip, err := netip.ParseAddr(strings.TrimSpace(string(b)))
	if e != nil || err != nil || res.StatusCode != 200 || !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsUnspecified() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) {
		return "", unavailable
	}
	return ip.String(), nil
}

func (j job) owned(rows []observed) ([]string, bool) {
	desired := map[string]bool{}
	for _, p := range j.ranges() {
		desired[p] = true
	}
	var ids []string
	for _, r := range rows {
		if r.marker != j.marker {
			continue
		}
		if !desired[r.Ports] || r.id == "" || r.Source != j.cidr || !strings.EqualFold(r.Protocol, "tcp") || !strings.EqualFold(r.Policy, "accept") || r.Conditional {
			return nil, false
		}
		delete(desired, r.Ports)
		ids = append(ids, r.id)
	}
	return ids, true
}
func (a *app) tick() {
	a.Lock()
	defer a.Unlock()
	n := time.Now().Unix()
	for i, g := range a.Grants {
		if g.Status == "active" && g.Expires <= n {
			if a.update(func(s *state) error {
				s.Grants[i].Status = "expired"
				s.record("系统", s.resource(g.Resource).Name, "授权到期")
				return nil
			}) != nil {
				log.Print("cannot persist expiry")
				return
			}
			g.Status = "expired"
		}
		if !g.pending() || g.Retry > n || g.Phase == "ready" && g.Status == "active" {
			continue
		}
		j := job{g.ID, g.Group, g.Region, g.Marker, g.CIDR, g.Ports, g.Phase, g.Status, g.Expires}
		if a.reconcile(j, n) != nil {
			log.Print("cloud reconciliation pending")
		}
		return
	}
}
func (a *app) reconcile(j job, n int64) error {
	save := func(phase string, delay int64, action string) error {
		return a.update(func(s *state) error {
			for i := range s.Grants {
				g := &s.Grants[i]
				if g.ID != j.id {
					continue
				}
				if action != "" && g.Phase != phase {
					s.record(s.pass(g.PID).Owner, s.resource(g.Resource).Name, action+" · "+j.group+" · "+j.cidr+" · "+j.ports)
				}
				g.Phase = phase
				g.Retry = time.Now().Unix() + delay
				if (phase == "failed" || phase == "covered" || phase == "rollback") && g.Status == "active" {
					g.Status = "revoked"
				}
				return nil
			}
			return invalid
		})
	}
	v := a.cloud
	active := j.status == "active" && j.expires > n
	w, ok := v.Reader.(writer)
	if j.phase == "queued" && (!active || !ok || v.Region != j.region) {
		return save("failed", 0, "未写入，请检查连接")
	}
	if !ok || v.Region != j.region {
		return save("rollback", 30, "连接中断，请恢复凭据并核对回收")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rows, e := w.inspect(ctx, j.group)
	if e != nil {
		if j.phase == "queued" {
			return save("failed", 0, "读取安全组失败，未写入")
		}
		return save("rollback", 20, "无法核对规则，待回收")
	}
	ids, safe := j.owned(rows)
	if !safe {
		return save("rollback", 60, "规则发生变化，请人工核对")
	}
	if active && j.phase == "queued" {
		parts, canonical, err := parsePorts(j.ports)
		ip, err2 := netip.ParsePrefix(j.cidr)
		if err != nil || err2 != nil || ip.Bits() != ip.Addr().BitLen() {
			return save("failed", 0, "范围无效")
		}
		var rules []rule
		for _, r := range rows {
			rules = append(rules, r.rule)
		}
		p := comparePorts(rules, ip.Addr(), parts, canonical, 1)
		if p.covered {
			return save("covered", 0, "已有允许规则覆盖申请范围，未新增，原规则不受倒计时影响")
		}
		if p.conflict {
			return save("failed", 0, "已有重叠或无法识别的规则，未写入")
		}
		if e = save("checking", 2, "正在写入"); e != nil {
			return e
		}
		if time.Now().Unix() >= j.expires {
			return save("failed", 0, "已过期，未写入")
		}
		if w.add(ctx, j) != nil {
			return save("rollback", 5, "写入未确认，检查回收")
		}
		return nil
	}
	if active && j.phase == "checking" {
		if len(ids) > 0 && len(ids) == len(j.ranges()) {
			return save("ready", 0, "已确认云端规则")
		}
		return save("rollback", 5, "未确认全部规则，检查回收")
	}
	if len(ids) > 0 {
		if w.remove(ctx, j.group, ids) != nil {
			return save("rollback", 20, "撤销失败，正在重试")
		}
		return save("removing", 2, "正在核对回收")
	}
	if j.phase == "rollback" {
		return save("checkingRemoval", 15, "再次核对云端")
	}
	if active && (j.phase == "switching" || j.phase == "removing") {
		return a.update(func(s *state) error {
			for i := range s.Grants {
				g := &s.Grants[i]
				if g.ID != j.id {
					continue
				}
				if g.NextCIDR == "" || g.Status != "active" {
					return invalid
				}
				g.CIDR = g.NextCIDR
				g.NextCIDR = ""
				g.Marker = ruleMarker()
				g.Phase = "queued"
				g.Retry = 0
				s.record(s.pass(g.PID).Owner, s.resource(g.Resource).Name, "旧地址已回收，准备放行新地址")
				return nil
			}
			return invalid
		})
	}
	return save("removed", 0, "云端已无本次规则")
}
