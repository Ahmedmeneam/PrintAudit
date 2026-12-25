package main

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type tc struct {
	t *testing.T
	s *store
}

func (c tc) do(method, path, body string, hdr map[string]string, cookies ...*http.Cookie) (*httptest.ResponseRecorder, map[string]any) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "10.0.0.7:5555"
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	for _, k := range cookies {
		r.AddCookie(k)
	}
	w := httptest.NewRecorder()
	c.s.handler().ServeHTTP(w, r)
	var m map[string]any
	json.Unmarshal(w.Body.Bytes(), &m)
	return w, m
}

func TestManager(t *testing.T) {
	d := t.TempDir()
	save(filepath.Join(d, "config.json"), Config{PassHash: hashPW("correct-horse-1"), RecoveryHash: hashPW("rk"), RetentionDays: 30})
	s, err := openStore(d)
	if err != nil {
		t.Fatal(err)
	}
	c := tc{t, s}
	pa := map[string]string{"X-PA": "1"}

	// login: wrong password, throttle, right password
	if w, _ := c.do("POST", "/api/login", `{"password":"nope"}`, nil); w.Code != 401 {
		t.Fatal("bad login accepted")
	}
	w, _ := c.do("POST", "/api/login", `{"password":"correct-horse-1"}`, nil)
	if w.Code != 200 || len(w.Result().Cookies()) == 0 {
		t.Fatal("login failed")
	}
	ck := w.Result().Cookies()[0]
	if w, _ := c.do("GET", "/api/data", "", nil); w.Code != 401 {
		t.Fatal("data without session")
	}
	if w, _ := c.do("POST", "/api/devices", `{}`, nil, ck); w.Code != 401 {
		t.Fatal("POST without CSRF header")
	}
	if w, _ := c.do("GET", "/", "", nil); w.Code != 302 {
		t.Fatal("no redirect to login")
	}
	for i := 0; i < 5; i++ {
		c.do("POST", "/api/login", `{"password":"x"}`, nil)
	}
	if w, _ := c.do("POST", "/api/login", `{"password":"correct-horse-1"}`, nil); w.Code != 429 {
		t.Fatal("no throttle")
	}
	s.fails = map[string][]time.Time{}

	// add device, pair with its code, ingest, dedupe
	c.do("POST", "/api/devices", `{"Action":"add","Name":"UV","Color":"#112233"}`, pa, ck)
	var dev *Device
	for _, x := range s.cfg.Devices {
		dev = x
	}
	if dev == nil || dev.State != "pending" || len(dev.Code) != 6 {
		t.Fatal("device not created")
	}
	if w, _ := c.do("POST", "/api/pair", `{"code":"000000"}`, nil); w.Code != 403 {
		t.Fatal("wrong code paired")
	}
	w, m := c.do("POST", "/api/pair", `{"code":"`+dev.Code+`"}`, nil)
	tok, _ := m["token"].(string)
	if w.Code != 200 || tok == "" {
		t.Fatal("pairing failed")
	}
	if w, _ := c.do("POST", "/api/pair", `{"code":"`+dev.Code+`"}`, nil); w.Code == 200 {
		t.Fatal("code reused")
	}
	h := map[string]string{"Authorization": "Bearer " + tok, "X-Device": dev.ID}
	ev := `[{"ID":"aaaaaaa1","Kind":"delete","Path":"D:\\x.txt","Time":` + "1" + `},{"ID":"aaaaaaa2","Kind":"bogus"}]`
	if w, _ := c.do("POST", "/api/events", ev, map[string]string{"Authorization": "Bearer bad", "X-Device": dev.ID}); w.Code != 403 {
		t.Fatal("bad token accepted")
	}
	for i := 0; i < 2; i++ {
		if w, _ := c.do("POST", "/api/events", ev, h); w.Code != 200 {
			t.Fatal("ingest failed")
		}
	}
	if len(s.events) != 1 || len(s.pending) != 1 {
		t.Fatalf("events=%d pending=%d", len(s.events), len(s.pending))
	}
	_, m = c.do("GET", "/api/data", "", nil, ck)
	if len(m["events"].([]any)) != 1 || m["colors"].(map[string]any)["delete"] == "" {
		t.Fatal("data wrong")
	}

	// tamper-evident chain
	s.verify()
	if s.integrity != "" || s.events[0].Hash == "" {
		t.Fatal("chain should be intact: " + s.integrity)
	}
	s.events[0].Path = "edited"
	s.verify()
	if s.integrity == "" {
		t.Fatal("edit not detected")
	}
	s.events[0].Path, s.integrity = "D:\\x.txt", ""
	if !strings.HasSuffix(s.fullCode(&Device{Code: "123456"}), strings.ToUpper(s.fp[:12])) {
		t.Fatal("pairing code must carry the certificate pin")
	}
	if w, _ := c.do("GET", "/api/brand", "", nil); w.Code != 200 {
		t.Fatal("brand is public")
	}
	c.do("POST", "/api/brand", `{"Name":"ZS Print"}`, pa, ck)
	if s.cfg.BrandName != "ZS Print" {
		t.Fatal("brand name")
	}
	if w, _ := c.do("GET", "/api/export", "", nil, ck); !strings.Contains(w.Body.String(), "Deleted") {
		t.Fatal("csv export")
	}
	// phone (TLS) sessions are view-only unless the desktop window allows management
	rq := httptest.NewRequest("POST", "/api/devices", strings.NewReader(`{"Action":"add","Name":"X","Color":"#112233"}`))
	rq.TLS, rq.RemoteAddr = &tls.ConnectionState{}, "10.0.0.9:1"
	rq.Header.Set("X-PA", "1")
	rq.AddCookie(ck)
	rw := httptest.NewRecorder()
	s.handler().ServeHTTP(rw, rq)
	if rw.Code != 401 {
		t.Fatalf("phone could manage: %d", rw.Code)
	}
	c.do("POST", "/api/settings", `{"RemoteManage":true}`, pa, ck)
	if !s.cfg.RemoteManage {
		t.Fatal("desktop window could not allow phone management")
	}
	s.cfg.RemoteManage = false
	// settings change colors; edit device; revoke
	c.do("POST", "/api/settings", `{"Colors":{"delete":"#000001","evil":"#000002"}}`, pa, ck)
	if s.colors()["delete"] != "#000001" || s.cfg.Colors["evil"] != "" {
		t.Fatal("color settings")
	}
	c.do("POST", "/api/devices", `{"ID":"`+dev.ID+`","Action":"edit","Name":"UV2","Color":"#abcdef"}`, pa, ck)
	if s.cfg.Devices[dev.ID].Name != "UV2" {
		t.Fatal("edit")
	}
	c.do("POST", "/api/devices", `{"ID":"`+dev.ID+`","Action":"remove"}`, pa, ck)
	if w, _ := c.do("POST", "/api/events", ev, h); w.Code != 403 {
		t.Fatal("revoked device still accepted")
	}

	// archive keeps old events in monthly files
	s.events[0].Received = time.Now().AddDate(0, -3, 0).Unix()
	s.archive()
	if len(s.events) != 0 {
		t.Fatal("not archived")
	}
	if m, _ := filepath.Glob(filepath.Join(d, "archive", "*.jsonl")); len(m) != 1 {
		t.Fatal("archive file missing")
	}
	if s.cfg.Anchor == "" {
		t.Fatal("anchor not kept")
	}
	if r, _ := openStore(d); len(r.events) != 0 || len(r.cfg.Devices) != 1 || r.integrity != "" {
		t.Fatal("persistence")
	}
	if !checkPW(s.cfg.RecoveryHash, "rk") || checkPW(s.cfg.RecoveryHash, "rk2") {
		t.Fatal("hash")
	}
}

func TestPinnedPairing(t *testing.T) {
	d := t.TempDir()
	save(filepath.Join(d, "config.json"), Config{PassHash: hashPW("x"), RecoveryHash: hashPW("y")})
	s, err := openStore(d)
	if err != nil {
		t.Fatal(err)
	}
	cert, _, _ := ensureCert(d)
	srv := httptest.NewUnstartedServer(s.handler())
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	srv.StartTLS()
	defer srv.Close()
	dev := &Device{ID: "d1", Name: "UV", Color: "#112233", State: "pending", Code: "424242", CodeExp: time.Now().Add(time.Minute).Unix()}
	s.cfg.Devices["d1"] = dev
	good := s.fullCode(dev)

	bad := agentCfg{Server: srv.URL}
	if pair(&bad, "424242-"+strings.Repeat("0", 12)) == nil || bad.Token != "" {
		t.Fatal("a manager with another certificate must be refused")
	}
	c := agentCfg{Server: srv.URL}
	if err := pair(&c, good); err != nil || c.Token == "" || c.Pin != s.fp {
		t.Fatalf("pairing failed: %v", err)
	}
	// the paired agent can send events over the pinned connection; a wrong pin cannot
	req, _ := http.NewRequest("POST", srv.URL+"/api/events", strings.NewReader(`[{"ID":"e1e1e1e1","Kind":"modify","Path":"D:\\a.txt","Time":1}]`))
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("X-Device", c.DeviceID)
	res, err := pinned(c.Pin, nil).Do(req)
	if err != nil || res.StatusCode != 200 || len(s.events) != 1 {
		t.Fatalf("send failed: %v", err)
	}
	if _, err := pinned(strings.Repeat("a", 64), nil).Get(srv.URL + "/login"); err == nil {
		t.Fatal("wrong pin accepted")
	}
}

type httpCookie struct{ Name, Value string }

func (c *httpCookie) c() *http.Cookie { return &http.Cookie{Name: c.Name, Value: c.Value} }
func mustRead(p string) []byte        { b, _ := os.ReadFile(p); return b }
