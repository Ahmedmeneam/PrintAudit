package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPhonePermissions(t *testing.T) {
	dir := t.TempDir()
	if err := save(filepath.Join(dir, "config.json"), Config{PassHash: hashPW("manager-password"), RecoveryHash: hashPW("rk")}); err != nil {
		t.Fatal(err)
	}
	s, e := openStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.sess["desktop"] = time.Now().Add(time.Hour)
	local := &http.Cookie{Name: "pa_session", Value: "desktop"}
	do := func(remote bool, method, path, body string, cookies ...*http.Cookie) (*httptest.ResponseRecorder, map[string]any) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("X-PA", "1")
		r.RemoteAddr = "127.0.0.1:5432"
		if remote {
			r.TLS = &tls.ConnectionState{}
			r.RemoteAddr = "10.0.0.5:5555"
		}
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, r)
		var m map[string]any
		json.Unmarshal(w.Body.Bytes(), &m)
		return w, m
	}
	must := func(w *httptest.ResponseRecorder, want int) {
		t.Helper()
		if w.Code != want {
			t.Fatalf("want %d, got %d: %s", want, w.Code, w.Body.String())
		}
	}
	w, _ := do(true, "POST", "/api/login", `{"password":"manager-password"}`)
	must(w, 401)
	w, _ = do(false, "POST", "/api/phones", `{"Action":"limit","Limit":1}`, local)
	must(w, 200)
	w, m := do(false, "POST", "/api/phones", `{"Action":"add","Name":"Test phone"}`, local)
	must(w, 200)
	code := m["code"].(string)
	if len(code) != 32 {
		t.Fatal("bad code")
	}
	var id string
	for k := range s.cfg.Phones {
		id = k
	}
	w, _ = do(false, "POST", "/api/phones", `{"Action":"add","Name":"second"}`, local)
	must(w, 400)
	w, m = do(false, "GET", "/api/phones", "", local)
	must(w, 200)
	if strings.Contains(w.Body.String(), "CodeHash") || strings.Contains(w.Body.String(), code) {
		t.Fatal("credential leak")
	}
	w, _ = do(true, "POST", "/api/login", `{"password":"`+code+`"}`)
	must(w, 400) // a password must be chosen when pairing
	w, _ = do(true, "POST", "/api/login", `{"password":"`+code+`","new":"phone-pass"}`)
	must(w, 200)
	ck := w.Result().Cookies()
	if len(ck) != 2 {
		t.Fatal("expected two cookies")
	}
	w, _ = do(true, "POST", "/api/login", `{"password":"`+code+`"}`)
	must(w, 401)
	// Later logins use the password, on the paired browser only.
	var paired *http.Cookie
	for _, c := range ck {
		if c.Name == "pa_phone" {
			paired = c
		}
	}
	w, _ = do(true, "POST", "/api/login", `{"password":"phone-pass"}`)
	must(w, 401)
	w, _ = do(true, "POST", "/api/login", `{"password":"wrong-pass"}`, paired)
	must(w, 401)
	w, _ = do(true, "POST", "/api/login", `{"password":"phone-pass"}`, paired)
	must(w, 200)
	ck = w.Result().Cookies()
	w, _ = do(true, "GET", "/api/data", "", ck...)
	must(w, 200)
	for _, p := range []string{"/api/export", "/api/security", "/api/phones"} {
		w, _ = do(true, "GET", p, "", ck...)
		must(w, 403)
	}
	for _, p := range []string{"/api/devices", "/api/settings", "/api/purge", "/api/reset", "/api/tg", "/api/signout-all", "/api/brand"} {
		w, _ = do(true, "POST", p, `{"Action":"add","Name":"x","Color":"#112233","RemoteManage":true}`, ck...)
		must(w, 403)
	}
	edit := `{"Action":"edit","ID":"` + id + `","Name":"Test phone","Allowed":true,"Permissions":{"dashboard":true,"operations":true,"device_add":true,"notifications":true}}`
	w, _ = do(false, "POST", "/api/phones", edit, local)
	must(w, 200)
	w, _ = do(true, "POST", "/api/devices", `{"Action":"add","Name":"x","Color":"#112233"}`, ck...)
	must(w, 200)
	w, _ = do(true, "POST", "/api/devices", `{"Action":"remove"}`, ck...)
	must(w, 403)
	w, _ = do(true, "POST", "/api/settings", `{"Alert":{"delete":true}}`, ck...)
	must(w, 200)
	w, _ = do(true, "POST", "/api/settings", `{"Alert":{},"PurgeDays":1}`, ck...)
	must(w, 403)
	w, _ = do(true, "POST", "/api/settings", `{"Alert":{},"RemoteManage":true}`, ck...)
	must(w, 403)
	w, _ = do(true, "GET", "/api/thumb?id=abc", "", ck...)
	must(w, 403)
	w, _ = do(true, "GET", "/api/data", "", local)
	must(w, 401)
	w, _ = do(false, "POST", "/api/phones", strings.Replace(edit, `"Allowed":true`, `"Allowed":false`, 1), local)
	must(w, 200)
	w, _ = do(true, "GET", "/api/data", "", ck...)
	must(w, 401)
	// Renewing ends the pairing: the old password stops working.
	w, _ = do(false, "POST", "/api/phones", `{"Action":"renew","ID":"`+id+`"}`, local)
	must(w, 200)
	w, _ = do(true, "POST", "/api/login", `{"password":"phone-pass"}`, paired)
	must(w, 401)
	// The registrations, limit and permissions persist, but sessions do not.
	s2, e := openStore(dir)
	if e != nil || s2.cfg.PhoneLimit != 1 || s2.cfg.Phones[id].Allowed {
		t.Fatal("settings did not persist")
	}
}
func TestBrandIcon(t *testing.T) {
	dir := t.TempDir()
	im := image.NewNRGBA(image.Rect(0, 0, 50, 100))
	im.Set(20, 40, color.NRGBA{255, 0, 0, 255})
	var b bytes.Buffer
	png.Encode(&b, im)
	os.WriteFile(filepath.Join(dir, "logo.png"), b.Bytes(), 0600)
	for _, size := range []int{192, 512} {
		v := brandPNG(dir, size)
		c, e := png.DecodeConfig(bytes.NewReader(v))
		if e != nil || c.Width != size || c.Height != size {
			t.Fatalf("invalid brand icon %v", e)
		}
	}
	os.Remove(filepath.Join(dir, "logo.png"))
	if len(brandPNG(dir, 192)) == 0 {
		t.Fatal("missing fallback")
	}
}
func TestTailscaleRange(t *testing.T) {
	for _, s := range []string{"100.64.0.1", "100.127.255.254"} {
		if !validTailIP(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"100.1.1.1", "100.128.0.1", "192.168.0.1", "garbage"} {
		if validTailIP(s) {
			t.Fatal(s)
		}
	}
}
