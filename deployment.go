package main

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// The installation key lives outside the state file and is never returned to a browser.
func (a *app) vault() (cipher.AEAD, error) {
	path := os.Getenv("FRIGATE_KEY_FILE")
	if path == "" {
		return nil, errors.New("no key file")
	}
	info, e := os.Stat(path)
	if e != nil || info.Mode().Perm()&0007 != 0 {
		return nil, invalid
	}
	key, e := os.ReadFile(path)
	if e != nil || len(key) != 32 {
		return nil, invalid
	}
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCMWithRandomNonce(block)
}
func (a *app) seal(q connection) ([]byte, error) {
	v, e := a.vault()
	if e != nil {
		return nil, e
	}
	raw, e := json.Marshal(q)
	if e != nil {
		return nil, e
	}
	return v.Seal(nil, nil, raw, []byte("FriGate/ak/"+q.Region)), nil
}
func (a *app) storedAK() connection {
	bad := connection{}
	v, e := a.vault()
	if e != nil {
		return bad
	}
	raw, e := v.Open(nil, nil, a.Sealed, []byte("FriGate/ak/"+a.Region))
	var q connection
	if e != nil || json.Unmarshal(raw, &q) != nil || q.Mode != "ak" || q.Region != a.Region {
		return bad
	}
	return q
}
func (a *app) restoreAK() cloudView { return a.storedAK().view() }
func (a *app) clientAddress(r *http.Request) (string, error) {
	if a.origin == "" {
		return a.ipLookup(r.Context())
	}
	host, _, e := net.SplitHostPort(r.RemoteAddr)
	peer, err := netip.ParseAddr(host)
	if e != nil || err != nil || !peer.IsLoopback() {
		return "", invalid
	}
	ip, e := netip.ParseAddr(r.Header.Get("X-FriGate-IP"))
	ip = ip.Unmap()
	if e != nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" {
		return "", invalid
	}
	for _, prefix := range []string{"100.64.0.0/10", "0.0.0.0/8", "240.0.0.0/4", "198.18.0.0/15", "192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24", "2001:db8::/32"} {
		if netip.MustParsePrefix(prefix).Contains(ip) {
			return "", invalid
		}
	}
	return ip.String(), nil
}

// An Origin is a scheme and authority, never a full page or a URL with credentials.
func validOrigin(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || raw != "https://"+u.Host || strings.HasSuffix(u.Host, ":") {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		return err == nil && n > 0
	}
	return true
}

func (a *app) allowed(r *http.Request) bool {
	if a.origin == "" {
		return true
	}
	if r.Header.Get("X-Forwarded-Proto") != "https" {
		return false
	}
	expected := a.origin
	if a.adminOrigin != "" {
		path := r.URL.Path
		admin := path == "/admin" || path == "/api/session" || strings.HasPrefix(path, "/api/admin/")
		if admin {
			expected = a.adminOrigin
		}
		if !strings.HasPrefix(path, "/assets/") && r.Header.Get("X-FriGate-Site") != expected {
			return false
		}
	}
	if r.Method == "POST" && r.Header.Get("Origin") != expected {
		return false
	}
	host, _, e := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	return e == nil && ip.IsLoopback() && strings.HasPrefix(a.origin, "https://")
}
