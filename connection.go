package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"regexp"
	"strings"

	"time"

	ecs "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/aliyun/credentials-go/credentials"
)

var regionID = regexp.MustCompile(`^[a-z]{2,4}-[a-z0-9-]{2,36}$`)

type connection struct{ Mode, Region, ID, Secret, Token string }

func (q connection) view() cloudView {
	bad := cloudView{"unavailable", "", nil}
	if q.Mode == "sample" {
		return cloudView{"sample", "示例地域", sampleReader{}}
	}
	region := strings.TrimSpace(q.Region)
	if !regionID.MatchString(region) {
		return bad
	}
	cfg := &openapi.Config{Endpoint: dara.String("ecs." + region + ".aliyuncs.com"), RegionId: &region, Protocol: dara.String("HTTPS"), ConnectTimeout: dara.Int(3000), ReadTimeout: dara.Int(6000)}
	switch q.Mode {
	case "role":
		cred, e := credentials.NewCredential(&credentials.Config{Type: dara.String("ecs_ram_role"), DisableIMDSv1: dara.Bool(true), EnableIMDSv2: dara.Bool(true)})
		if e != nil {
			return bad
		}
		cfg.Credential = cred
	case "ak", "sts":
		if q.ID == "" || q.Secret == "" || (q.Mode == "sts" && q.Token == "") || (q.Mode == "ak" && q.Token != "") || strings.ContainsAny(q.ID+q.Secret+q.Token, " \r\n\t") {
			return bad
		}
		cfg.AccessKeyId = &q.ID
		cfg.AccessKeySecret = &q.Secret
		if q.Mode == "sts" {
			cfg.SecurityToken = &q.Token
		}
	default:
		return bad
	}
	client, e := ecs.NewClient(cfg)
	if e != nil {
		return bad
	}
	return cloudView{"readonly", region, sdkReader{client, region}}
}

func (a *app) connection(w http.ResponseWriter, r *http.Request) {
	v := a.cloud
	ctx, cancel := context.WithTimeout(r.Context(), 14*time.Second)
	defer cancel()
	var q struct {
		connection
		Group, Address string
		Resource       int
	}
	if r.Method == "POST" && json.NewDecoder(r.Body).Decode(&q) != nil {
		w.WriteHeader(400)
		return
	}
	count := 0
	for _, g := range a.Grants {
		if g.pending() {
			count++
		}
	}
	switch r.Method + " " + r.URL.Path {
	case "GET /api/admin/cloud/connection":
		target := ""
		if v.Region == a.Region && v.Reader != nil && v.Source != "sample" {
			target = a.Group
		}
		_, vaultErr := a.vault()
		reply(w, object{"PersistentAK": vaultErr == nil, "Group": target, "Outstanding": count, "Mode": a.mode, "Source": v.Source, "Region": v.Region, "HasEnv": cloudFromEnv().Source != "sample"})
	case "POST /api/admin/cloud/connection":
		reuse := q.Mode == "ak" && q.ID == "" && q.Secret == "" && a.Mode == "ak"
		if reuse {
			region := q.Region
			q.connection = a.storedAK()
			q.Region = region
		}
		next := q.view()
		if q.Mode == "env" {
			next = cloudFromEnv()
			if next.Source == "sample" {
				w.WriteHeader(400)
				return
			}
		}
		if next.Reader == nil {
			w.WriteHeader(400)
			return
		}
		if count > 0 && next.Region != a.Region {
			w.WriteHeader(409)
			return
		}
		if next.Source != "sample" {
			if _, e := next.Reader.groups(ctx); e != nil {
				w.WriteHeader(502)
				return
			}
		}
		e := a.update(func(s *state) error {
			s.Sealed = nil
			s.Mode = q.Mode
			if q.Mode == "ak" {
				if sealed, err := a.seal(q.connection); err == nil {
					s.Sealed = sealed
				} else if a.origin == "" {
					s.Mode = "sample"
				} else {
					return invalid
				}
			}
			if s.Mode == "sts" {
				s.Mode = "sample"
			}
			if next.Region != s.Region || (!reuse && count == 0) {
				s.Group = ""
			}
			s.Region = next.Region
			s.record("管理员", s.Region, "切换阿里云连接")
			return nil
		})
		if e == nil {
			a.mode = q.Mode
			a.cloud = next
		}
		finish(w, e, nil)
	case "GET /api/admin/cloud/groups":
		if v.Reader == nil {
			w.WriteHeader(503)
			return
		}
		groups, e := v.Reader.groups(ctx)
		if e != nil {
			w.WriteHeader(502)
			return
		}
		reply(w, object{"Groups": groups, "Region": v.Region, "Source": v.Source})
	case "POST /api/admin/cloud/target", "POST /api/admin/cloud/preview":
		if v.Reader == nil || q.Group == "" {
			w.WriteHeader(400)
			return
		}
		groups, e := v.Reader.groups(ctx)
		if e != nil {
			w.WriteHeader(502)
			return
		}
		valid := false
		for _, g := range groups {
			if g.ID == q.Group {
				valid = true
			}
		}
		if !valid {
			w.WriteHeader(400)
			return
		}
		rows, e := v.Reader.rules(ctx, q.Group)
		if e != nil {
			w.WriteHeader(502)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/target") {
			if q.Region != v.Region || v.Source == "sample" {
				w.WriteHeader(400)
				return
			}
			e = a.update(func(s *state) error {
				s.Region = v.Region
				s.Group = q.Group
				s.record("管理员", q.Group, "启用真实放行")
				return nil
			})
			finish(w, e, nil)
			return
		}
		ip, err := netip.ParseAddr(strings.TrimSpace(q.Address))
		if err != nil || !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
			w.WriteHeader(400)
			return
		}
		parts, ports, err := parsePorts(a.resource(q.Resource).Ports)
		if err != nil {
			w.WriteHeader(409)
			return
		}
		plan := comparePorts(rows, ip, parts, ports, 10080)
		plan.Source = v.Source
		plan.Region = v.Region
		reply(w, plan)
	default:
		w.WriteHeader(404)
	}
}
