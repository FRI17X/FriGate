package main

import (
	"bytes"
	"encoding/json"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminSessionProtection(t *testing.T) {
	a := testApp(t)
	a.origin = "https://example.org"
	password := secret()
	var err error
	a.Admin, err = bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	login := func(action, pw, ip string, now int64, admin bool, want int) *httptest.ResponseRecorder {
		body, _ := json.Marshal(object{"Action": action, "Password": pw})
		r := httptest.NewRequest("POST", "http://localhost/api/session", bytes.NewReader(body))
		r.RemoteAddr = "127.0.0.1:443"
		r.Header.Set("X-FriGate-IP", ip)
		w := httptest.NewRecorder()
		a.login(w, r, admin, now)
		if w.Code != want {
			t.Fatalf("status %d, expected %d", w.Code, want)
		}
		return w
	}
	login("login", secret(), "1.1.1.1", 100, false, 401)
	login("login", secret(), "1.1.1.1", 102, false, 401)
	w := login("login", password, "1.1.1.1", 104, false, 429)
	if w.Header().Get("Retry-After") != "2" {
		t.Fatal("retry")
	}
	login("login", password, "8.8.8.8", 104, false, 204)
	old := a.admin
	w = login("login", password, "1.1.1.1", 106, false, 204)
	c := w.Result().Cookies()[0]
	if old == a.admin || len(a.loginFailures) != 0 || !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/gate/api" || c.Value != a.admin {
		t.Fatal("cookie or reset")
	}
	w = login("logout", "", "1.1.1.1", 107, true, 204)
	if w.Result().Cookies()[0].MaxAge >= 0 || a.admin != "" || a.until != 0 {
		t.Fatal("logout")
	}
}
func TestLoginCooldown(t *testing.T) {
	a := testApp(t)
	for i := int64(0); i < 12; i++ {
		a.loginFailure("local", i*310)
	}
	if v := a.loginFailures["local"]; v.next != 11*310+300 {
		t.Fatal("cap")
	}
	a.loginFailure("local", 5000)
	if a.loginFailures["local"].next != 5002 {
		t.Fatal("expiry")
	}
}
