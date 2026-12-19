package main

import (
	"encoding/json"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
)

func sessionPath(origin, uri string) string {
	if origin != "" || strings.HasPrefix(uri, "/gate/api/") {
		return "/gate/api"
	}
	return "/api"
}

type loginDelay struct{ failures, next, expires int64 }

// Only the local reverse proxy supplies the client address in HTTPS mode.
// Group IPv6 privacy addresses within the same /64.
func (a *app) loginSource(r *http.Request) string {
	if a.origin == "" {
		return "local"
	}
	raw, err := a.clientAddress(r)
	if err != nil {
		return "unknown"
	}
	ip, err := netip.ParseAddr(raw)
	if err != nil {
		return "unknown"
	}
	if ip.Is6() {
		return netip.PrefixFrom(ip, 64).Masked().String()
	}
	return ip.String()
}

func (a *app) loginFailure(source string, n int64) {
	if a.loginFailures == nil {
		a.loginFailures = make(map[string]loginDelay)
	}
	for k, v := range a.loginFailures {
		if v.expires <= n {
			delete(a.loginFailures, k)
		}
	}
	if _, ok := a.loginFailures[source]; !ok && len(a.loginFailures) >= 1024 {
		source = "overflow"
	}
	v := a.loginFailures[source]
	v.failures = min(9, v.failures+1)
	v.next = n + min(300, int64(1)<<v.failures)
	v.expires = n + 900
	a.loginFailures[source] = v
	a.retry = n + 2
	log.Printf("admin login failed, cooldown=%ds", v.next-n)
}

func (a *app) login(w http.ResponseWriter, r *http.Request, admin bool, n int64) {
	if r.Method == "GET" {
		reply(w, object{"setup": len(a.Admin) == 0, "authenticated": admin})
		return
	}
	var q struct{ Action, Password string }
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		w.WriteHeader(400)
		return
	}
	cookie := &http.Cookie{Name: "fg_session", Path: sessionPath(a.origin, r.RequestURI), Secure: a.origin != "", HttpOnly: true, SameSite: http.SameSiteStrictMode}
	if q.Action == "logout" {
		if admin {
			a.admin = ""
			a.until = 0
			log.Print("admin logout")
		}
		cookie.MaxAge = -1
		http.SetCookie(w, cookie)
		w.WriteHeader(204)
		return
	}
	source := a.loginSource(r)
	delay, known := a.loginFailures[source]
	if !known && len(a.loginFailures) >= 1024 {
		delay = a.loginFailures["overflow"]
	}
	if next := max(a.retry, delay.next); n < next {
		w.Header().Set("Retry-After", strconv.FormatInt(next-n, 10))
		w.WriteHeader(429)
		return
	}
	if len(q.Password) < 12 || len(q.Password) > 72 {
		w.WriteHeader(400)
		return
	}
	if q.Action == "setup" && len(a.Admin) == 0 {
		hash, e := bcrypt.GenerateFromPassword([]byte(q.Password), 12)
		if e != nil || a.update(func(s *state) error { s.Admin = hash; return nil }) != nil {
			w.WriteHeader(500)
			return
		}
	} else if q.Action != "login" || bcrypt.CompareHashAndPassword(a.Admin, []byte(q.Password)) != nil {
		a.loginFailure(source, n)
		w.WriteHeader(401)
		return
	}
	delete(a.loginFailures, source)
	log.Print("admin login succeeded")
	a.admin = secret()
	a.until = n + 28800
	cookie.Value = a.admin
	cookie.MaxAge = 28800
	http.SetCookie(w, cookie)
	w.WriteHeader(204)
}
func (a *app) resources(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var q struct {
			Action string
			Item   resource
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil || (q.Action != "create" && q.Action != "delete") {
			w.WriteHeader(400)
			return
		}
		if q.Action == "delete" {
			id := q.Item.ID
			e := a.update(func(s *state) error {
				res := s.resource(id)
				if id < 1 || res.ID == 0 || s.Deleted[id] {
					return invalid
				}
				if s.Deleted == nil {
					s.Deleted = map[int]bool{}
				}
				s.Deleted[id] = true
				for i := range s.Passes {
					p := &s.Passes[i]
					if p.RID == id {
						p.Status = "revoked"
						p.Digest = nil
						p.Public = nil
					}
				}
				for i := range s.Grants {
					g := &s.Grants[i]
					if g.Resource == id && g.Status == "active" {
						g.Status = "revoked"
					}
				}
				s.record("管理员", res.Name, "删除资源并吊销关联通行证")
				return nil
			})
			if e != nil {
				finish(w, e, nil)
				return
			}
		} else {
			name := strings.TrimSpace(q.Item.Name)
			_, ports, e := parsePorts(q.Item.Ports)
			if e != nil || name == "" || len(name) > 100 {
				w.WriteHeader(409)
				return
			}
			e = a.update(func(s *state) error {
				id := 1
				for _, v := range s.Resources {
					if !s.Deleted[v.ID] && v.Name == name {
						return invalid
					}
					id = max(id, v.ID+1)
				}
				s.Resources = append(s.Resources, resource{id, name, ports})
				s.record("管理员", name, "添加资源")
				return nil
			})
			if e != nil {
				finish(w, e, nil)
				return
			}
		}
	}
	visible := []resource{}
	for _, v := range a.Resources {
		if !a.Deleted[v.ID] {
			visible = append(visible, v)
		}
	}
	reply(w, object{"Resources": visible, "Events": a.Events})
}
func (a *app) tickets(w http.ResponseWriter, r *http.Request, n int64) {
	if r.Method == "GET" {
		out := []object{}
		for _, p := range a.Passes {
			if p.Deleted || a.Deleted[p.RID] {
				continue
			}
			if p.Until <= n && p.Status != "revoked" {
				p.Status = "expired"
			}
			phase := ""
			for _, g := range a.Grants {
				if g.PID == p.ID {
					phase = g.display()
					break
				}
			}
			out = append(out, object{"ID": p.ID, "RID": p.RID, "Owner": p.Owner, "Status": p.Status, "Minutes": p.Minutes, "Until": p.Until, "Group": p.Group, "Phase": phase})
		}
		reply(w, out)
		return
	}
	var q struct {
		Action, Name, Region, Group string
		ID, RID, Minutes            int
	}
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		w.WriteHeader(400)
		return
	}
	code := ""
	e := a.update(func(s *state) error {
		p := s.pass(q.ID)
		label := ""
		if q.Action == "create" {
			name := strings.TrimSpace(q.Name)
			if name == "" || len(name) > 80 || strings.ContainsAny(name, "\n\r\t") || s.Deleted[q.RID] || s.resource(q.RID).ID == 0 || !validMinutes(q.Minutes) {
				return invalid
			}
			if a.cloud.Source == "sample" {
				if q.Group != "" {
					return invalid
				}
				q.Region = ""
			} else if a.cloud.Reader == nil || q.Region != a.cloud.Region || q.Group == "" || q.Group != s.Group {
				return invalid
			}
			id := 1
			for _, v := range s.Passes {
				id = max(id, v.ID+1)
			}
			s.Passes = append([]pass{{ID: id, RID: q.RID, Owner: fmt.Sprintf("%s · #%d", name, id), Minutes: q.Minutes, Region: q.Region, Group: q.Group}}, s.Passes...)
			p = &s.Passes[0]
		} else if p == nil || p.Deleted || (p.Status == "revoked" && q.Action != "delete") {
			return invalid
		}
		switch q.Action {
		case "create", "rebind":
			code = secret()
			p.Digest = digest(code)
			p.Public = nil
			p.Status = "invited"
			p.Until = n + 86400
			label = "签发邀请码"
		case "revoke", "delete":
			p.Digest = nil
			p.Public = nil
			p.Status = "revoked"
			label = "吊销"
			if q.Action == "delete" {
				p.Deleted = true
				label = "删除通行证"
			}
		case "pause":
			if p.Status != "bound" {
				return invalid
			}
			p.Status = "paused"
			label = "暂停"
		case "resume":
			if p.Status != "paused" || p.Until <= n {
				return invalid
			}
			p.Status = "bound"
			label = "恢复"
		default:
			return invalid
		}
		for i, g := range s.Grants {
			if g.PID == p.ID && g.Status == "active" {
				s.Grants[i].Status = "revoked"
			}
		}
		s.record("管理员 → "+p.Owner, s.resource(p.RID).Name, label)
		return nil
	})
	if e == nil {
		for k, v := range a.sessions {
			if v.id == q.ID {
				delete(a.sessions, k)
			}
		}
	}
	finish(w, e, object{"code": code})
}
