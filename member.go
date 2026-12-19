package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func secret() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
func ruleMarker() string {
	return "FriGate-" + secret()
}
func digest(s string) []byte { v := sha256.Sum256([]byte(s)); return v[:] }

type session struct {
	id    int
	until int64
}
type challenge struct {
	pub, hash []byte
	until     int64
}

func (a *app) device(w http.ResponseWriter, r *http.Request, n int64) {
	var q struct {
		Code, Nonce       string
		Public, Signature []byte
	}
	if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&q) != nil {
		w.WriteHeader(400)
		return
	}
	if r.URL.Path == "/api/device/challenge" {
		for k, v := range a.challenges {
			if v.until <= n {
				delete(a.challenges, k)
			}
		}
		if len(q.Public) != 65 || len(a.challenges) >= 1024 {
			w.WriteHeader(400)
			return
		}
		nonce := "FriGate-v1." + secret()
		var hash []byte
		if q.Code != "" {
			hash = digest(q.Code)
		}
		a.challenges[nonce] = challenge{q.Public, hash, n + 60}
		reply(w, object{"nonce": nonce})
		return
	}
	c := a.challenges[q.Nonce]
	delete(a.challenges, q.Nonce)
	sig := q.Signature
	if c.until <= n || len(sig) != 64 {
		w.WriteHeader(401)
		return
	}
	curve := elliptic.P256()
	x, y := elliptic.Unmarshal(curve, c.pub)
	if x == nil || !ecdsa.Verify(&ecdsa.PublicKey{Curve: curve, X: x, Y: y}, digest(q.Nonce), new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		w.WriteHeader(401)
		return
	}
	var id int
	for _, p := range a.Passes {
		if p.Until <= n {
			continue
		}
		if len(c.hash) > 0 {
			if bytes.Equal(p.Public, c.pub) {
				w.WriteHeader(409)
				return
			}
			if p.Status == "invited" && bytes.Equal(p.Digest, c.hash) {
				id = p.ID
			}
		} else if p.Status == "paused" && bytes.Equal(p.Public, c.pub) {
			w.WriteHeader(http.StatusLocked)
			return
		} else if p.Status == "bound" && bytes.Equal(p.Public, c.pub) {
			id = p.ID
		}
	}
	if id == 0 {
		w.WriteHeader(401)
		return
	}
	if len(c.hash) > 0 {
		e := a.update(func(s *state) error {
			p := s.pass(id)
			p.Public = c.pub
			p.Digest = nil
			p.Status = "bound"
			p.Until = n + 90*86400
			s.record(p.Owner, s.resource(p.RID).Name, "绑定浏览器")
			return nil
		})
		if e != nil {
			w.WriteHeader(500)
			return
		}
	}
	for k, v := range a.sessions {
		if v.until <= n {
			delete(a.sessions, k)
		}
	}
	token := secret()
	a.sessions[token] = session{id, n + 3600}
	http.SetCookie(w, &http.Cookie{Name: "fg_member", Value: token, Path: sessionPath(a.origin, r.RequestURI), MaxAge: 3600, Secure: a.origin != "", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	owner := a.pass(id).Owner
	reply(w, object{"owner": strings.TrimSuffix(owner, " · #"+strconv.Itoa(id))})
}
func (g grant) pending() bool {
	return g.Phase != "" && g.Phase != "covered" && g.Phase != "failed" && g.Phase != "removed"
}
func (g grant) display() string {
	if g.Phase == "ready" && g.Status != "active" {
		return "removing"
	}
	return g.Phase
}

// Display handles stay stable across tabs until restart. Authorization still checks the pass.
func (a *app) grantHandle(id int) int {
	return int(binary.BigEndian.Uint64(digest(a.aliasKey+strconv.Itoa(id))) >> 12)
}
func (a *app) access(w http.ResponseWriter, r *http.Request, n int64) {
	cookie, err := r.Cookie("fg_member")
	if err != nil {
		w.WriteHeader(401)
		return
	}
	user := a.sessions[cookie.Value]
	p := a.pass(user.id)
	if user.until <= n || p == nil || p.Status != "bound" || p.Until <= n {
		w.WriteHeader(401)
		return
	}
	res := a.resource(p.RID)
	if r.Method == "POST" {
		var q struct {
			Action      string
			ID, Minutes int
			IDs         []int
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil || len(q.IDs) > 1 {
			w.WriteHeader(400)
			return
		}
		if len(q.IDs) == 1 {
			q.ID = q.IDs[0]
		}
		var cidr string
		if q.Action == "apply" || q.Action == "update" {
			if q.ID != 1 || !validMinutes(q.Minutes) || q.Minutes > p.Minutes {
				w.WriteHeader(409)
				return
			}
			for _, g := range a.Grants {
				if q.Action == "apply" && g.PID == p.ID && (g.Status == "active" || g.pending()) {
					w.WriteHeader(409)
					return
				}
			}
			if p.Group != "" {
				if a.cloud.Region != p.Region || a.cloud.Reader == nil {
					w.WriteHeader(503)
					return
				}
				ip, e := a.clientAddress(r)
				if e != nil {
					w.WriteHeader(502)
					return
				}
				cidr = ip + "/32"
				if strings.Contains(ip, ":") {
					cidr = ip + "/128"
				}
			}
		}
		e := a.update(func(s *state) error {
			switch q.Action {
			case "update":
				if cidr == "" {
					return invalid
				}
				for i := range s.Grants {
					g := &s.Grants[i]
					if g.PID != p.ID || g.Resource != p.RID || g.Status != "active" || g.Expires <= time.Now().Unix() {
						continue
					}
					if g.NextCIDR == cidr || g.CIDR == cidr && g.Phase == "ready" {
						return nil
					}
					if g.Phase != "ready" {
						return invalid
					}
					g.NextCIDR = cidr
					g.Phase = "switching"
					g.Retry = 0
					s.record(p.Owner, res.Name, "更新白名单 · "+g.CIDR+" → "+cidr)
					return nil
				}
				return invalid
			case "apply":
				now := time.Now().Unix()
				if now >= p.Until {
					return invalid
				}
				g := grant{ID: s.Sequence + 1, PID: p.ID, Resource: p.RID, Status: "active", Minutes: q.Minutes, Created: now, Expires: min(p.Until, now+int64(q.Minutes)*60), Ports: res.Ports, Group: p.Group, Region: p.Region, CIDR: cidr}
				label := "模拟授权"
				if p.Group != "" {
					g.Marker = ruleMarker()
					g.Phase = "queued"
					label = "请求云端放行"
				}
				s.record(p.Owner, res.Name, label)
				s.Grants = append([]grant{g}, s.Grants...)
				return nil
			case "revoke":
				for i, g := range s.Grants {
					if g.PID == p.ID && a.grantHandle(g.ID) == q.ID && g.Status == "active" {
						s.Grants[i].Status = "revoked"
						s.record(p.Owner, res.Name, "请求撤销")
						return nil
					}
				}
			}
			return invalid
		})
		if e != nil {
			finish(w, e, nil)
			return
		}
	}
	grants := []object{}
	for _, g := range a.Grants {
		if g.PID == p.ID {
			grants = append(grants, object{"ID": a.grantHandle(g.ID), "Resource": 1, "Minutes": g.Minutes, "Created": g.Created, "Expires": g.Expires, "Status": g.Status, "Phase": g.display(), "CIDR": g.CIDR})
		}
	}
	displayIP := demoIP
	if a.origin != "" {
		displayIP, _ = a.clientAddress(r)
	}
	reply(w, object{"Remote": a.origin != "", "Live": p.Group != "", "Grants": grants, "Now": time.Now().Unix(), "IP": displayIP, "Resources": []object{{"ID": 1, "Name": res.Name, "Ports": res.Ports, "Kind": "TCP", "Limit": p.Minutes}}})
}
