package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"testing"
	"time"
)

func bind(t *testing.T, a *app, code string) string {
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	pub := elliptic.Marshal(key.Curve, key.X, key.Y)
	challenge := func() object {
		nonce := call(t, a, "device/challenge", object{"Code": code, "Public": pub}, "", 200)["nonce"].(string)
		r, s, e := ecdsa.Sign(rand.Reader, key, digest(nonce))
		if e != nil {
			t.Fatal(e)
		}
		return object{"Nonce": nonce, "Signature": append(r.FillBytes(make([]byte, 32)), s.FillBytes(make([]byte, 32))...)}
	}
	bad := challenge()
	bad["Signature"] = make([]byte, 64)
	call(t, a, "device/verify", bad, "", 401)
	q := challenge()
	call(t, a, "device/verify", q, "", 200)
	call(t, a, "device/verify", q, "", 401)
	code = ""
	return call(t, a, "device/verify", challenge(), "", 200)["testCookie"].(string)
}
func TestDevicePass(t *testing.T) {
	a := testApp(t)
	a.Resources = []resource{{1, "test", "22"}}
	issue := object{"Action": "create", "RID": 1, "Minutes": 10081, "Name": "demo"}
	call(t, a, "admin/passes", issue, "admin", 409)
	issue["Minutes"] = 10080
	code := call(t, a, "admin/passes", issue, "admin", 200)["code"].(string)
	token := bind(t, a, code)
	if len(a.Passes[0].Digest) != 0 {
		t.Fatal("invite survived")
	}
	call(t, a, "change", object{"Action": "apply", "ID": 2, "Minutes": 60}, token, 409)
	call(t, a, "change", object{"Action": "apply", "ID": 1, "Minutes": 10081}, token, 409)
	req := object{"Action": "apply", "ID": 1, "Minutes": 10080}
	call(t, a, "change", req, token, 200)
	call(t, a, "change", req, token, 409)
	if a.Grants[0].Expires-a.Grants[0].Created != 604800 {
		t.Fatal("week")
	}
	a.Grants[0].Expires = time.Now().Unix()
	a.tick()
	if a.Grants[0].Status != "expired" {
		t.Fatal("expiry")
	}
	call(t, a, "admin/passes", object{"Action": "pause", "ID": 1}, "admin", 200)
	call(t, a, "state", nil, token, 401)
}

func TestMemberPrivacy(t *testing.T) {
	a := testApp(t)
	a.Resources = []resource{{87, "test", "22"}}
	invite := call(t, a, "admin/passes", object{"Action": "create", "Name": "tester", "RID": 87, "Minutes": 30}, "admin", 200)
	c := bind(t, a, invite["code"].(string))
	data := call(t, a, "change", object{"Action": "apply", "ID": 1, "Minutes": 30}, c, 200)
	g := data["Grants"].([]any)[0].(map[string]any)
	res := data["Resources"].([]any)[0].(map[string]any)
	for _, key := range []string{"Group", "Region", "Marker", "PID", "NextCIDR", "Retry", "token"} {
		for _, row := range []map[string]any{data, g, res} {
			if _, ok := row[key]; ok {
				t.Fatal("private field", key)
			}
		}
	}
	if g["Resource"] != float64(1) || res["ID"] != float64(1) || a.Grants[0].Resource != 87 {
		t.Fatal("resource mapping")
	}
	call(t, a, "change", object{"Action": "revoke", "ID": g["ID"]}, c, 200)
	if a.Grants[0].Status != "revoked" {
		t.Fatal("revoke")
	}
}
