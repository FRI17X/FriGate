package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestOriginConfiguration(t *testing.T) {
	for _, v := range []string{"https://gate.example.org", "https://localhost:8443", "https://[::1]"} {
		if !validOrigin(v) {
			t.Fatalf("rejected %q", v)
		}
	}
	for _, v := range []string{"", "https://", "http://localhost", "https://example.org/", "https://example.org/gate", "https://user@example.org", "https://example.org?debug", "https://example.org#test", "https://example.org:65536"} {
		if validOrigin(v) {
			t.Fatalf("accepted %q", v)
		}
	}
}

func TestProxyBoundary(t *testing.T) {
	a := testApp(t)
	a.origin = "https://example.org"
	r := httptest.NewRequest("POST", "http://localhost/api/change", nil)
	r.Header.Set("Origin", a.origin)
	r.Header.Set("X-Forwarded-Proto", "https")
	r.Header.Set("X-FriGate-IP", "1.1.1.1")
	r.Header.Set("X-Forwarded-For", "8.8.8.8")
	if a.allowed(r) {
		t.Fatal("accepted direct connection")
	}
	r.RemoteAddr = "127.0.0.1:6789"
	if !a.allowed(r) {
		t.Fatal("rejected proxy")
	}
	if ip, e := a.clientAddress(r); e != nil || ip != "1.1.1.1" {
		t.Fatal("wrong source")
	}
	r.Header.Set("Origin", "https://other.example")
	if a.allowed(r) {
		t.Fatal("foreign origin")
	}
	for _, bad := range []string{"", "1.1.1.1, 8.8.8.8", "127.0.0.1", "10.0.0.1", "0.0.0.0/0", "::1", "169.254.169.254"} {
		r.Header.Set("X-FriGate-IP", bad)
		if _, err := a.clientAddress(r); err == nil {
			t.Fatal("invalid IP")
		}
	}
}
func TestEncryptedCredential(t *testing.T) {
	a := testApp(t)
	t.Setenv("FRIGATE_KEY_FILE", filepath.Join(t.TempDir(), "root"))
	if e := os.WriteFile(os.Getenv("FRIGATE_KEY_FILE"), digest(secret()), 0600); e != nil {
		t.Fatal(e)
	}
	q := connection{Mode: "ak", Region: "cn-beijing", ID: secret(), Secret: secret()}
	sealed, e := a.seal(q)
	if runtime.GOOS == "windows" {
		if e != invalid || sealed != nil {
			t.Fatal("refuse file-based credentials without a POSIX permission check")
		}
		return
	}
	if e != nil {
		t.Fatal(e)
	}
	if e = a.update(func(s *state) error { s.Mode = "ak"; s.Region = q.Region; s.Sealed = sealed; return nil }); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(a.file)
	if e != nil || bytes.Contains(data, []byte(q.Secret)) || bytes.Contains(data, []byte(q.ID)) {
		t.Fatal("credentials not protected")
	}
	b, e := load(a.file)
	if e != nil || b.cloud.Reader == nil {
		t.Fatal("restart")
	}
	b.Sealed[0] ^= 1
	if b.restoreAK().Reader != nil {
		t.Fatal("tampered credentials")
	}
}
func TestPublicInit(t *testing.T) {
	t.Setenv("FRIGATE_ORIGIN", "https://example.org")
	if _, e := load(filepath.Join(t.TempDir(), "fresh")); e == nil {
		t.Fatal("public bootstrap")
	}
}
func TestGatePreview(t *testing.T) {
	if os.Getenv("LOCAL_UI_TEST") != "1" {
		t.Skip()
	}
	a := testApp(t)
	a.Admin = nil
	handler := a.handler()
	mux := http.NewServeMux()
	mux.Handle("/gate/", http.StripPrefix("/gate", handler))
	srv := http.Server{Addr: "127.0.0.1:17818", Handler: mux}
	if e := srv.ListenAndServe(); e != http.ErrServerClosed {
		t.Fatal(e)
	}
}

func TestSplitOrigins(t *testing.T) {
	a := testApp(t)
	a.origin = "https://example.org"
	a.adminOrigin = "https://admin.example.org"
	for _, path := range []string{"/admin", "/api/session", "/api/admin/passes", "/api/state", "/api/device/verify", "/api/change"} {
		want, other := a.origin, a.adminOrigin
		if path == "/admin" || path == "/api/session" || path == "/api/admin/passes" {
			want, other = other, want
		}
		r := httptest.NewRequest("POST", "http://localhost"+path, nil)
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("X-Forwarded-Proto", "https")
		r.Header.Set("X-FriGate-Site", want)
		r.Header.Set("Origin", want)
		if !a.allowed(r) {
			t.Fatal(path)
		}
		r.Header.Set("Origin", other)
		if a.allowed(r) {
			t.Fatal("foreign origin", path)
		}
		r.Method = "GET"
		r.Header.Set("X-FriGate-Site", other)
		if a.allowed(r) {
			t.Fatal("wrong site", path)
		}
	}
}
