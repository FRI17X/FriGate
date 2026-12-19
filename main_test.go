package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func testApp(t *testing.T) *app {
	t.Helper()
	t.Setenv("FRIGATE_ECS_REGION", "")
	a, e := load(filepath.Join(t.TempDir(), "state.json"))
	if e != nil {
		t.Fatal(e)
	}
	a.Admin = digest(secret())
	a.admin = secret()
	a.until = time.Now().Unix() + 60
	a.ipLookup = func(context.Context) (string, error) { return demoIP, nil }
	return a
}
func call(t *testing.T, a *app, path string, q any, auth string, want int) object {
	t.Helper()
	b, e := json.Marshal(q)
	if e != nil {
		t.Fatal(e)
	}
	method := "GET"
	if q != nil {
		method = "POST"
	}
	r := httptest.NewRequest(method, "http://localhost/api/"+path, bytes.NewReader(b))
	r.Header.Set("X-FriGate", "local")
	r.Header.Set("Content-Type", "application/json")
	if auth == "admin" {
		r.AddCookie(&http.Cookie{Name: "fg_session", Value: a.admin})
	} else {
		r.AddCookie(&http.Cookie{Name: "fg_member", Value: auth})
	}
	w := httptest.NewRecorder()
	a.handler().ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s got %d want %d", path, w.Code, want)
	}
	var out object
	json.Unmarshal(w.Body.Bytes(), &out)
	if path == "device/verify" && want == 200 {
		if _, ok := out["token"]; ok {
			t.Fatal("member token in JSON")
		}
		for _, c := range w.Result().Cookies() {
			if c.Name == "fg_member" && c.HttpOnly && c.SameSite == http.SameSiteStrictMode && c.MaxAge == 3600 {
				out["testCookie"] = c.Value
			}
		}
	}
	return out
}
func TestPreview(t *testing.T) {
	if os.Getenv("LOCAL_UI_TEST") != "1" {
		t.Skip()
	}
	a := testApp(t)
	a.Admin = nil
	a.Resources = []resource{{1, "开发环境", "22"}}
	srv := http.Server{Addr: "127.0.0.1:17818", Handler: a.handler()}
	time.AfterFunc(45*time.Second, func() { srv.Close() })
	if e := srv.ListenAndServe(); e != http.ErrServerClosed {
		t.Fatal(e)
	}
}
func TestPersist(t *testing.T) {
	a := testApp(t)
	call(t, a, "admin/change", object{"Action": "create", "Item": resource{Name: "开发", Ports: "22,3000-3010,3002"}}, "admin", 200)
	b, e := load(a.file)
	if e != nil || b.resource(1).Ports != "22, 3000-3010" {
		t.Fatal("persistence")
	}
	info, e := os.Stat(a.file)
	// Windows reports the read-only flag, not POSIX permission bits.
	if e != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0600) {
		t.Fatal("mode")
	}
	a.file = filepath.Join(t.TempDir(), "missing", "state")
	call(t, a, "admin/change", object{"Action": "create", "Item": resource{Name: "test", Ports: "22"}}, "admin", 500)
	if len(a.Resources) != 1 {
		t.Fatal("partial commit")
	}
}
