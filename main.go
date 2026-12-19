package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed web/dist
var assets embed.FS

const demoIP = "203.0.113.26"

var invalid = errors.New("invalid request")

type object = map[string]any
type resource struct {
	ID          int
	Name, Ports string
}
type pass struct {
	Deleted                      bool
	ID, RID, Minutes             int
	Owner, Status, Group, Region string
	Until                        int64
	Digest, Public               []byte
}
type grant struct {
	NextCIDR                                          string
	ID, PID, Resource, Minutes                        int
	Created, Expires, Retry                           int64
	Status, Phase, CIDR, Marker, Group, Region, Ports string
}
type event struct {
	ID                  int
	At                  int64
	Actor, Name, Action string
}
type state struct {
	Deleted             map[int]bool
	Version, Sequence   int
	Admin               []byte
	Sealed              []byte
	Resources           []resource
	Passes              []pass
	Grants              []grant
	Events              []event
	Mode, Region, Group string
}
type app struct {
	adminOrigin string
	aliasKey    string
	sync.Mutex
	state
	file          string
	origin        string
	cloud         cloudView
	mode, admin   string
	until, retry  int64
	loginFailures map[string]loginDelay
	challenges    map[string]challenge
	sessions      map[string]session
	ipLookup      func(context.Context) (string, error)
}

func load(path string) (*app, error) {
	a := &app{adminOrigin: os.Getenv("FRIGATE_ADMIN_ORIGIN"), aliasKey: secret(), origin: os.Getenv("FRIGATE_ORIGIN"), ipLookup: publicIP, file: path, sessions: map[string]session{}, challenges: map[string]challenge{}, state: state{Version: 1, Resources: []resource{}, Passes: []pass{}, Grants: []grant{}, Events: []event{}}}
	b, e := os.ReadFile(path)
	if e == nil {
		if json.Unmarshal(b, &a.state) != nil || a.Version != 1 || len(a.Admin) == 0 {
			return nil, invalid
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	} else if _, err := os.Stat(filepath.Join(filepath.Dir(path), "demo.db")); err == nil {
		return nil, errors.New("legacy database found: migrate before starting")
	}
	for _, p := range a.Passes {
		if p.ID < 1 || a.resource(p.RID).ID == 0 || !validMinutes(p.Minutes) {
			return nil, invalid
		}
	}
	for _, g := range a.Grants {
		if a.pass(g.PID) == nil || g.pending() && (g.Marker == "" || g.Group == "" || g.Region == "") {
			return nil, invalid
		}
	}
	if a.origin != "" && !validOrigin(a.origin) {
		return nil, errors.New("invalid member origin")
	}
	if a.adminOrigin != "" && (!validOrigin(a.adminOrigin) || a.origin == "" || a.adminOrigin == a.origin) {
		return nil, errors.New("invalid admin origin")
	}
	if a.origin != "" && len(a.Admin) == 0 {
		return nil, errors.New("administrator must be initialized offline")
	}
	a.cloud = cloudFromEnv()
	a.mode = "env"
	if a.cloud.Source == "sample" {
		a.mode = "sample"
	}
	if a.Mode == "role" || a.Mode == "sample" {
		a.mode = a.Mode
		a.cloud = connection{Mode: a.Mode, Region: a.Region}.view()
	}
	if a.Mode == "ak" {
		a.mode = "ak"
		a.cloud = a.restoreAK()
	}
	return a, nil
}
func persist(path string, s state) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	dir := filepath.Dir(path)
	f, e := os.CreateTemp(dir, ".frigate-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	if e = os.Rename(f.Name(), path); e != nil {
		return e
	}
	if d, err := os.Open(dir); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

// Publish changes only after the complete replacement file is durable.
func (a *app) update(fn func(*state) error) error {
	var next state
	b, e := json.Marshal(a.state)
	if e != nil {
		return e
	}
	if e = json.Unmarshal(b, &next); e != nil {
		return e
	}
	if e = fn(&next); e != nil {
		return e
	}
	if len(next.Grants) > 200 {
		keep := next.Grants[:200]
		for _, g := range next.Grants[200:] {
			if g.pending() || g.Status == "active" {
				keep = append(keep, g)
			}
		}
		next.Grants = keep
	}
	if e = persist(a.file, next); e != nil {
		return e
	}
	a.state = next
	return nil
}
func (s *state) record(actor, name, action string) {
	s.Sequence++
	s.Events = append([]event{{s.Sequence, time.Now().Unix(), actor, name, action}}, s.Events...)
	if len(s.Events) > 200 {
		s.Events = s.Events[:200]
	}
}
func (s *state) resource(id int) resource {
	for _, r := range s.Resources {
		if r.ID == id {
			return r
		}
	}
	return resource{}
}
func (s *state) pass(id int) *pass {
	for i := range s.Passes {
		if s.Passes[i].ID == id {
			return &s.Passes[i]
		}
	}
	return nil
}
func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func finish(w http.ResponseWriter, e error, v any) {
	if e == invalid {
		w.WriteHeader(409)
	} else if e != nil {
		w.WriteHeader(500)
	} else if v == nil {
		w.WriteHeader(204)
	} else {
		reply(w, v)
	}
}
func (a *app) handler() http.Handler {
	web, _ := fs.Sub(assets, "web/dist")
	files := http.FileServer(http.FS(web))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.allowed(r) {
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self';style-src 'self' 'unsafe-inline';img-src 'self' data:;connect-src 'self' https://api64.ipify.org;object-src 'none';frame-ancestors 'none';base-uri 'self';form-action 'self'")
		host, _, e := net.SplitHostPort(r.Host)
		if e != nil {
			host = r.Host
		}
		if host != "localhost" && host != "127.0.0.1" && host != "::1" {
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			if r.URL.Path == "/admin" {
				r.URL.Path = "/"
			}
			files.ServeHTTP(w, r)
			return
		}
		if r.Method == "POST" {
			r.Body = http.MaxBytesReader(w, r.Body, 8192)
			if r.Header.Get("X-FriGate") != "local" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				w.WriteHeader(403)
				return
			}
		} else if r.Method != "GET" {
			w.WriteHeader(405)
			return
		}
		a.Lock()
		defer a.Unlock()
		n := time.Now().Unix()
		cookie, _ := r.Cookie("fg_session")
		admin := cookie != nil && a.admin != "" && subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(a.admin)) == 1 && a.until > n
		path := strings.TrimPrefix(r.URL.Path, "/api/")
		if strings.HasPrefix(path, "admin/") && !admin {
			w.WriteHeader(401)
			return
		}
		switch path {
		case "session":
			a.login(w, r, admin, n)
		case "device/challenge", "device/verify":
			a.device(w, r, n)
		case "admin/passes":
			a.tickets(w, r, n)
		case "admin/state", "admin/change":
			a.resources(w, r)
		case "state", "change":
			a.access(w, r, n)
		default:
			if strings.HasPrefix(path, "admin/cloud/") {
				a.connection(w, r)
			} else {
				w.WriteHeader(404)
			}
		}
	})
}
func main() {
	if e := os.MkdirAll("data", 0700); e != nil {
		log.Fatal(e)
	}
	addr := "127.0.0.1:17817"
	if os.Getenv("FRIGATE_CONTAINER") == "1" && os.Getenv("FRIGATE_ORIGIN") == "" {
		addr = ":17817"
	}
	l, e := net.Listen("tcp", addr)
	if e != nil {
		log.Fatal(e)
	}
	a, e := load("data/frigate.json")
	if e != nil {
		log.Fatal(e)
	}
	go func() {
		for range time.Tick(time.Second) {
			a.tick()
		}
	}()
	log.Print("FriGate http://127.0.0.1:17817")
	srv := http.Server{Handler: a.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 45 * time.Second}
	log.Fatal(srv.Serve(l))
}
