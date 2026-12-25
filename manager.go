package main

import (
	"bufio"
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"

	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"embed"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var web embed.FS

const (
	httpsAddr = ":8080"          // agents and phones (TLS)
	localAddr = "127.0.0.1:8081" // the desktop window only
)

type Device struct {
	ID, Name, Color, State, TokenHash, IP, Code string // State: pending, active, archived, removed
	Host                                        string `json:",omitempty"`
	AgentVersion                                string `json:",omitempty"`
	QueueBatches                                int    `json:",omitempty"`
	PreviewBatches                              int    `json:",omitempty"`
	CodeExp, Seen                               int64
}
type Config struct {
	PassHash, RecoveryHash, TgToken, TgChat, BrandName, Lang string
	Head, Anchor                                             string // tamper-evident chain: last hash, and hash before the live file starts
	Colors                                                   map[string]string
	Alert                                                    map[string]bool
	OfflineAlert, RemoteManage                               bool
	RetentionDays                                            int
	AlertTg                                                  map[string]bool
	PreviewOff                                               bool
	PreviewMaxMB, PurgeDays                                  int
	Devices                                                  map[string]*Device
	Phones                                                   map[string]*Phone
	PhoneLimit                                               int
	PhoneConfigured                                          bool
}

var kinds = []string{"create", "modify", "replace", "delete", "rename", "move", "denied", "tamper", "gap"}
var labels = map[string]string{"create": "إنشاء", "modify": "تعديل", "replace": "استبدال", "delete": "حذف", "rename": "إعادة تسمية", "move": "نقل", "denied": "محاولة حذف مرفوضة", "tamper": "العبث بسجل الأمان", "gap": "انقطاع الرصد"}
var labelsEN = map[string]string{"create": "Created", "modify": "Modified", "replace": "Replaced", "delete": "Deleted", "rename": "Renamed", "move": "Moved", "denied": "Delete denied", "tamper": "Security log tampering", "gap": "Monitoring gap"}
var defColors = map[string]string{"create": "#5fae8e", "modify": "#d4a24c", "replace": "#d98a5c", "delete": "#d9626b", "rename": "#6a9bd6", "move": "#9b86d1", "denied": "#c46aa6", "tamper": "#8b93a0", "gap": "#dba358"}
var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type EV struct {
	Event
	SourceName string
}
type store struct {
	sync.Mutex
	stress        *stressRun
	dir, fp       string
	cfg           Config
	events        []Event
	ids           map[string]bool
	lateThumbs    map[string]bool
	previewByKey  map[string]string
	byID          map[string]int
	indexLen      int
	indexLast     string
	secondStats   map[int64]statBucket
	sess          map[string]time.Time
	phoneSessions map[string]phoneSession
	fails         map[string][]time.Time
	pending       []Event
	pendingTg     []Event
	extra         []string
	online        map[string]bool
	integrity     string // empty = chain intact
	alock         sync.Mutex
}

func eq(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
func sum(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

func hashPW(pw string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	k := passwordKey(pw, salt)
	return hex.EncodeToString(salt) + "$" + hex.EncodeToString(k)
}
func checkPW(stored, pw string) bool {
	p := strings.SplitN(stored, "$", 2)
	if len(p) != 2 {
		return false
	}
	salt, err := hex.DecodeString(p[0])
	if err != nil {
		return false
	}
	k := passwordKey(pw, salt)
	return eq(hex.EncodeToString(k), p[1])
}

// ensureCert creates the manager's self-signed certificate once; agents pin its fingerprint.
func ensureCert(dir string) (tls.Certificate, string, error) {
	cp, kp := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if c, err := tls.LoadX509KeyPair(cp, kp); err == nil {
		h := sha256.Sum256(c.Certificate[0])
		return c, hex.EncodeToString(h[:]), nil
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	host, _ := os.Hostname()
	t := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: "PrintAudit Manager"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(10, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, DNSNames: []string{"localhost", host}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}}
	as, _ := net.InterfaceAddrs()
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
			t.IPAddresses = append(t.IPAddresses, n.IP)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	kb, _ := x509.MarshalECPrivateKey(key)
	if err = os.WriteFile(cp, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); err == nil {
		err = os.WriteFile(kp, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}), 0600)
	}
	if err != nil {
		return tls.Certificate{}, "", err
	}
	return ensureCert(dir)
}

func chainHash(e Event) string { // hash of the event with its own Hash empty, bound to the previous hash
	e.Hash = ""
	b, _ := json.Marshal(e)
	h := sha256.Sum256(append([]byte(e.Prev), b...))
	return hex.EncodeToString(h[:])
}

func openStore(dir string) (*store, error) {
	s := &store{dir: dir, ids: map[string]bool{}, sess: map[string]time.Time{}, fails: map[string][]time.Time{}, online: map[string]bool{}}
	if err := load(filepath.Join(dir, "config.json"), &s.cfg); err != nil {
		return nil, err
	}
	if _, fp, err := ensureCert(dir); err != nil {
		return nil, err
	} else {
		s.fp = fp
	}
	s.defaults()
	if f, err := os.Open(filepath.Join(dir, "events.jsonl")); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 16<<20)
		for sc.Scan() {
			var e Event
			if json.Unmarshal(sc.Bytes(), &e) == nil {
				s.events, s.ids[e.ID] = append(s.events, e), true
			}
		}
	}
	s.lateThumbs = map[string]bool{}
	if entries, err := os.ReadDir(filepath.Join(s.dir, "thumbs")); err == nil {
		for _, ent := range entries {
			if !ent.IsDir() && strings.HasSuffix(ent.Name(), ".jpg") {
				s.lateThumbs[strings.TrimSuffix(ent.Name(), ".jpg")] = true
			}
		}
	}
	s.verify()
	return s, nil
}
func (s *store) defaults() {
	if s.cfg.Phones == nil {
		s.cfg.Phones = map[string]*Phone{}
	}
	if !s.cfg.PhoneConfigured {
		s.cfg.PhoneLimit = 3
		s.cfg.PhoneConfigured = true
	}
	if s.cfg.Devices == nil {
		s.cfg.Devices = map[string]*Device{}
	}
	if s.cfg.Colors == nil {
		s.cfg.Colors = map[string]string{}
	}
	if s.cfg.Alert == nil {
		s.cfg.Alert = map[string]bool{"delete": true, "modify": true, "replace": true, "gap": true}
	}
	if s.cfg.AlertTg == nil {
		s.cfg.AlertTg = map[string]bool{}
		for k, v := range s.cfg.Alert {
			s.cfg.AlertTg[k] = v
		}
	}
	if s.cfg.PreviewMaxMB == 0 {
		s.cfg.PreviewMaxMB = 1024
	}
	if s.cfg.RetentionDays == 0 {
		s.cfg.RetentionDays = 30
	}
	if s.cfg.Lang == "" {
		s.cfg.Lang = "ar"
	}
}
func (s *store) saveCfg() error { return save(filepath.Join(s.dir, "config.json"), s.cfg) }

// verify walks the hash chain; it notices edited, removed or reordered log lines (not a proof against a determined administrator).
func (s *store) verify() {
	prev, n := s.cfg.Anchor, 0
	for i, e := range s.events {
		if e.Hash == "" { // written before the chain existed
			continue
		}
		if e.Prev != prev || chainHash(e) != e.Hash {
			s.integrity = fmt.Sprintf("event #%d does not match its hash", i+1)
			s.audit("", "integrity_fail", s.integrity)
			return
		}
		prev, n = e.Hash, n+1
	}
	if n > 0 && s.cfg.Head != "" && prev != s.cfg.Head {
		s.integrity = "the newest events were removed"
		s.audit("", "integrity_fail", s.integrity)
	}
}

func (s *store) audit(ip, action, detail string) { // security trail, separate from file events
	s.alock.Lock()
	defer s.alock.Unlock()
	f, err := os.OpenFile(filepath.Join(s.dir, "security.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(map[string]any{"Time": time.Now().Unix(), "IP": ip, "Action": action, "Detail": detail})
	f.Write(append(b, '\n'))
}
func (s *store) readAudit() []map[string]any {
	s.alock.Lock()
	defer s.alock.Unlock()
	out := []map[string]any{}
	f, err := os.Open(filepath.Join(s.dir, "security.jsonl"))
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var m map[string]any
		if json.Unmarshal(sc.Bytes(), &m) == nil {
			out = append([]map[string]any{m}, out...)
		}
	}
	if len(out) > 300 {
		out = out[:300]
	}
	return out
}

func (s *store) blocked(key string, max int, win time.Duration) bool {
	n := 0
	for _, t := range s.fails[key] {
		if time.Since(t) < win {
			n++
		}
	}
	return n >= max
}
func (s *store) fail(key string) { s.fails[key] = append(s.fails[key], time.Now()) }
func ipOf(r *http.Request) string {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	return h
}
func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
func errc(w http.ResponseWriter, code int, key string) {
	reply(w, code, map[string]string{"error": key})
}
func body(r *http.Request, v any) bool {
	return json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(v) == nil
}

// ---- agent API ----

func (s *store) pairH(w http.ResponseWriter, r *http.Request) {
	var in struct{ Code string }
	if r.Method != "POST" || !body(r, &in) {
		reply(w, 400, nil)
		return
	}
	s.Lock()
	defer s.Unlock()
	ip := ipOf(r)
	if s.blocked("pair"+ip, 5, 5*time.Minute) {
		reply(w, 429, nil)
		return
	}
	for _, d := range s.cfg.Devices {
		if d.State == "pending" && d.Code != "" && eq(d.Code, strings.TrimSpace(in.Code)) && time.Now().Unix() < d.CodeExp {
			tok := token(24)
			d.State, d.Code, d.TokenHash, d.IP = "active", "", sum(tok), ip
			if s.saveCfg() != nil {
				reply(w, 500, nil)
				return
			}
			s.audit(ip, "pair_ok", d.Name)
			reply(w, 200, map[string]string{"id": d.ID, "token": tok, "name": d.Name})
			return
		}
	}
	s.fail("pair" + ip)
	s.audit(ip, "pair_fail", "")
	reply(w, 403, nil)
}

var ingestSem = make(chan struct{}, 20) // at most 4 batches handled at once; the rest are told to come back in a moment
var idRe = regexp.MustCompile(`^[0-9a-f]{8,32}$`)

func (s *store) thumbPath(id string) string { return filepath.Join(s.dir, "thumbs", id+".jpg") }

func (s *store) ingest(w http.ResponseWriter, r *http.Request) {
	select {
	case ingestSem <- struct{}{}:
		defer func() { <-ingestSem }()
	case <-time.After(5 * time.Second): // wait our turn first; only then ask the device to retry
		w.Header().Set("Retry-After", "2")
		reply(w, 429, nil)
		return
	}
	var in []Event
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	// read the upload before locking, so a slow network never stalls the other devices
	bad := json.NewDecoder(io.LimitReader(r.Body, 16<<20)).Decode(&in) != nil
	// Write the pictures to disk before taking the lock, many at a time, so one
	// slow flush never makes every other device wait in line.
	var staged []string
	if !bad && r.Method == "POST" && s.deviceAllowed(r.Header.Get("X-Device"), tok) {
		staged = s.stagePreviews(in)
		defer func() {
			for _, p := range staged {
				if p != "" {
					os.Remove(p) // no-op once renamed into place
				}
			}
		}()
	}
	s.Lock()
	defer s.Unlock()
	d := s.cfg.Devices[r.Header.Get("X-Device")]
	if r.Method != "POST" || d == nil || d.State == "removed" || d.State == "pending" || tok == "" || !eq(d.TokenHash, sum(tok)) {
		s.fail("tok" + ipOf(r))
		if !s.blocked("tok"+ipOf(r), 20, time.Minute) {
			s.audit(ipOf(r), "bad_token", "")
		}
		reply(w, 403, nil)
		return
	}
	if bad {
		reply(w, 400, nil)
		return
	}
	d.IP, d.Seen = ipOf(r), time.Now().Unix()
	if h := strings.TrimSpace(r.Header.Get("X-PA-Host")); h != "" && len(h) <= 255 {
		d.Host = h
	}
	if v := r.Header.Get("X-PA-Version"); len(v) > 0 && len(v) <= 32 {
		d.AgentVersion = v
		if n, e := strconv.Atoi(r.Header.Get("X-PA-Queue-Batches")); e == nil && n >= 0 {
			d.QueueBatches = n
		}
		if n, e := strconv.Atoi(r.Header.Get("X-PA-Preview-Batches")); e == nil && n >= 0 {
			d.PreviewBatches = n
		}
	}
	f, err := os.OpenFile(filepath.Join(s.dir, "events.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		reply(w, 500, nil)
		return
	}
	defer f.Close()
	var fresh []Event
	seenBatch := map[string]bool{}
	s.ensureEventIndexes()
	head := s.cfg.Head
	if head == "" && len(s.events) > 0 {
		head = s.cfg.Anchor
	}
	var stressLog bytes.Buffer
	if v := r.Header.Get("X-PA-Stress"); v != "" {
		s.stressProgress(d, v)
	}
	for i, e := range in {
		pre := ""
		if i < len(staged) {
			pre = staged[i]
		}
		if !idRe.MatchString(e.ID) || labels[e.Kind] == "" {
			continue
		}
		if isStress(e.Path) { // measured, never recorded
			s.stressCount(d, e, pre != "")
			fmt.Fprintln(&stressLog, e.ID, e.Kind)
			continue
		}
		if seenBatch[e.ID] {
			continue
		}
		seenBatch[e.ID] = true
		if s.ids[e.ID] {
			if !s.indexedLatePreview(d.ID, e, pre) {
				reply(w, 500, nil)
				return
			}
			continue
		}
		if r.Header.Get("X-PA-Preview-Only") == "1" {
			continue
		}
		e.SourceAgent = s.sourceAgent(d.ID, e.Source, e.SourceHost)
		th := e.Thumb
		e.Thumb, e.TF, e.HasThumb = "", "", false
		e.Device, e.Received, e.Prev = d.ID, time.Now().Unix(), head
		if th == "" && e.Kind == "delete" && e.PreviewKey != "" && !s.cfg.PreviewOff {
			s.reusePreview(&e)
		}
		if th != "" && e.Kind != "denied" && e.Kind != "tamper" && !s.cfg.PreviewOff { // small picture of the file
			if b, err := base64.StdEncoding.DecodeString(th); err == nil && validJPEG(b) {
				os.MkdirAll(filepath.Join(s.dir, "thumbs"), 0700)
				if pre != "" && os.Rename(pre, s.thumbPath(e.ID)) == nil {
					e.HasThumb = true
				} else {
					e.HasThumb = writePreviewAtomic(s.thumbPath(e.ID), b) == nil
				}
			}
		}
		e.Hash = chainHash(e)
		head = e.Hash
		fresh = append(fresh, e)
	}
	if stressLog.Len() > 0 { // same disk cost as a real batch
		p := filepath.Join(s.dir, "stress.tmp")
		if st, e := os.Stat(p); e == nil && st.Size() > 8<<20 {
			os.Remove(p)
		}
		if sf, e := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600); e == nil {
			sf.Write(stressLog.Bytes())
			sf.Sync()
			sf.Close()
		}
	}
	// Append one batch, roll back an incomplete write before acknowledging.
	st, statErr := f.Stat()
	if statErr != nil {
		reply(w, 500, nil)
		return
	}
	var buf bytes.Buffer
	for _, e := range fresh {
		b, er := json.Marshal(e)
		if er != nil {
			reply(w, 500, nil)
			return
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	if len(fresh) > 0 {
		_, err = f.Write(buf.Bytes())
		if err == nil {
			err = f.Sync()
		}
		if err != nil {
			if e := f.Truncate(st.Size()); e != nil {
				s.integrity = "incomplete batch write; check disk"
			}
			f.Sync()
			reply(w, 500, nil)
			return
		}
	}

	for _, e := range fresh {
		s.events, s.ids[e.ID] = append(s.events, e), true
		s.indexEvent(e, len(s.events)-1)
		if s.cfg.Alert[e.Kind] {
			s.pending = append(s.pending, e)
		}
		if s.cfg.AlertTg[e.Kind] {
			s.pendingTg = append(s.pendingTg, e)
		}
	}
	if len(fresh) > 0 {
		s.cfg.Head = head
	}
	// A preview-only upload changes nothing in the configuration: skip that flush.
	if len(fresh) > 0 || r.Header.Get("X-PA-Preview-Only") != "1" {
		if err := s.saveCfg(); err != nil {
			reply(w, 500, nil)
			return
		}
	}
	reply(w, 200, map[string]any{"accepted": len(fresh), "preview": !s.cfg.PreviewOff, "maxMB": s.cfg.PreviewMaxMB, "stress": s.stressOrderFor()})
}

// ---- manager API (session cookie) ----

func (s *store) session(r *http.Request) bool {
	c, err := r.Cookie("pa_session")
	if err != nil {
		return false
	}
	s.Lock()
	defer s.Unlock()
	if r.TLS != nil {
		return s.phoneForLocked(r) != nil
	}
	exp, ok := s.sess[c.Value]
	if ok && time.Now().After(exp) {
		delete(s.sess, c.Value)
		ok = false
	}
	return ok
}
func (s *store) login(w http.ResponseWriter, r *http.Request) {
	t := token(32)
	s.Lock()
	s.sess[t] = time.Now().Add(8 * time.Hour)
	s.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "pa_session", Value: t, Path: "/", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode}) // gone when the window closes
}

func (s *store) loginH(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password, Key, New string }
	if r.TLS != nil && r.Method == "GET" { // tells the sign-in page which field to show
		s.Lock()
		p := s.ownPhoneLocked(r)
		paired := p != nil && p.PassHash != ""
		s.Unlock()
		reply(w, 200, map[string]bool{"paired": paired})
		return
	}
	if r.Method != "POST" || !body(r, &in) {
		reply(w, 400, nil)
		return
	}
	if r.TLS != nil {
		s.phoneLogin(w, r, in.Password, in.New)
		return
	}
	s.Lock()
	ip := ipOf(r)
	if s.blocked("login"+ip, 5, time.Minute) {
		s.Unlock()
		errc(w, 429, "too_many")
		return
	}
	ok, newKey := false, ""
	if in.Key != "" { // password reset with the recovery key; the key is single-use
		if len(in.New) < 10 {
			s.Unlock()
			errc(w, 400, "short_password")
			return
		}
		if checkPW(s.cfg.RecoveryHash, strings.TrimSpace(in.Key)) {
			newKey = token(16)
			s.cfg.PassHash, s.cfg.RecoveryHash, ok = hashPW(in.New), hashPW(newKey), true
			s.sess = map[string]time.Time{}
			s.phoneSessions = map[string]phoneSession{}
			s.saveCfg()
			s.audit(ip, "password_reset", "")
		}
	} else {
		ok = checkPW(s.cfg.PassHash, in.Password)
	}
	if !ok {
		s.fail("login" + ip)
		s.Unlock()
		s.audit(ip, "login_fail", "")
		time.Sleep(400 * time.Millisecond)
		errc(w, 401, "bad_credentials")
		return
	}
	s.Unlock()
	s.audit(ip, "login_ok", "")
	s.login(w, r)
	reply(w, 200, map[string]any{"ok": true, "newKey": newKey})
}

// filter applies the dashboard/export filters; perDevice caps rows per device (0 = no cap).
func (s *store) filter(q url.Values, perDevice, max int) []EV {
	dev, text := q.Get("device"), strings.ToLower(q.Get("q"))
	selected := map[string]bool{}
	for _, v := range q["kind"] {
		for _, k := range strings.Split(v, ",") {
			if k != "" {
				selected[k] = true
			}
		}
	}
	var from, to int64 = 0, 1 << 62
	fmt.Sscan(q.Get("from"), &from)
	fmt.Sscan(q.Get("to"), &to)
	out, per := []EV{}, map[string]int{}
	// Stop scanning once every visible device has its full share.
	want, full := 0, 0
	for id, d := range s.cfg.Devices {
		if d.State != "removed" && d.State != "pending" && (dev == "" && d.State != "archived" || dev == id) {
			want++
		}
	}
	for i := len(s.events) - 1; i >= 0 && len(out) < max && (want == 0 || full < want); i-- {
		e := s.events[i]
		d := s.cfg.Devices[e.Device]
		if d == nil || d.State == "removed" || d.State == "archived" && dev != d.ID || dev != "" && e.Device != dev || e.Time < from || e.Time >= to || perDevice > 0 && per[e.Device] >= perDevice {
			continue
		}
		if len(selected) > 0 && !selected[e.Kind] && !(selected["alerts"] && s.cfg.Alert[e.Kind]) {
			continue
		}
		if text != "" && !strings.Contains(strings.ToLower(e.Path+" "+e.OldPath), text) {
			continue
		}
		per[e.Device]++
		if perDevice > 0 && per[e.Device] == perDevice {
			full++
		}
		src := e.Source
		aid := e.SourceAgent
		if aid == "" {
			aid = s.sourceAgent(e.Device, e.Source, e.SourceHost)
		}
		if d := s.cfg.Devices[aid]; d != nil && d.Name != "" {
			src = d.Name
		}
		if src == "" {
			src = e.SourceHost
		}
		if !e.HasThumb && e.PreviewKey != "" {
			e.HasThumb = s.lateThumbs[e.ID]
		}
		out = append(out, EV{e, src})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time > out[j].Time })
	return out
}

func (s *store) fullCode(d *Device) string {
	if d.Code == "" {
		return ""
	}
	return d.Code + "-" + strings.ToUpper(s.fp[:12])
}

func (s *store) data(w http.ResponseWriter, r *http.Request) {
	s.Lock()
	now := time.Now().Unix()
	perms := map[string]bool{}
	for _, k := range phonePermissions {
		perms[k] = s.phoneCanLocked(r, k)
	}
	if p := s.phoneForLocked(r); p != nil {
		p.Seen = now
	}
	q := r.URL.Query()
	if !perms["filter"] {
		q = url.Values{}
	}
	type dv struct {
		ID, Name, Color, State, Code string
		Online                       bool
		Seen, CodeExp                int64
		AgentVersion                 string
		QueueBatches, PreviewBatches int
	}
	ds, online := []dv{}, 0
	for _, d := range s.cfg.Devices {
		if d.State == "removed" {
			continue
		}
		on := d.State == "active" && now-d.Seen < 90
		if on {
			online++
		}
		code := ""
		if perms["device_add"] || perms["device_edit"] {
			code = s.fullCode(d)
		}
		ds = append(ds, dv{d.ID, d.Name, d.Color, d.State, code, on, d.Seen, d.CodeExp, d.AgentVersion, d.QueueBatches, d.PreviewBatches})
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i].Name < ds[j].Name })
	day, dels, hours := s.dayStats(now)
	events, recent := []EV{}, []EV{}
	if perms["operations"] {
		events = s.filter(q, 200, 5000)
		recent = s.filter(url.Values{"kind": {"alerts"}}, 0, 20)
	}
	if !perms["previews"] {
		for i := range events {
			events[i].HasThumb = false
		}
		for i := range recent {
			recent[i].HasThumb = false
		}
	}
	if !perms["dashboard"] {
		day, dels = 0, 0
		hours = make([]int, 24)
	}
	readonly := true
	for _, k := range []string{"device_add", "device_edit", "device_remove", "settings", "notifications", "telegram", "purge", "password"} {
		if perms[k] {
			readonly = false
		}
	}
	chat := ""
	if perms["telegram"] {
		chat = s.cfg.TgChat
	}
	for i := range events {
		events[i].Contents = nil
	}
	for i := range recent {
		recent[i].Contents = nil
	}
	// Copy mutable configuration maps before unlocking.
	alert := map[string]bool{}
	for k, v := range s.cfg.Alert {
		alert[k] = v
	}
	alertTg := map[string]bool{}
	for k, v := range s.cfg.AlertTg {
		alertTg[k] = v
	}
	result := map[string]any{"permissions": perms, "devices": ds, "events": events, "now": now, "kinds": kinds,
		"colors": s.colors(), "alert": alert, "retention": s.cfg.RetentionDays, "telegram": s.cfg.TgToken != "", "tgChat": chat, "local": r.TLS == nil,
		"offlineAlert": s.cfg.OfflineAlert, "alertTg": alertTg, "preview": !s.cfg.PreviewOff, "previewMaxMB": s.cfg.PreviewMaxMB, "purgeDays": s.cfg.PurgeDays, "remoteManage": s.cfg.RemoteManage, "readonly": readonly, "recent": recent, "lan": lanIPs(), "tailscale": tailscaleIP(), "integrity": s.integrity, "lang": s.cfg.Lang,
		"stats": map[string]any{"online": online, "events24": day, "deletes24": dels, "hours": hours}}
	s.Unlock()
	reply(w, 200, result)
}
func (s *store) colors() map[string]string {
	m := map[string]string{}
	for _, k := range kinds {
		m[k] = defColors[k]
		if c := s.cfg.Colors[k]; colorRe.MatchString(c) {
			m[k] = c
		}
	}
	return m
}

func (s *store) export(w http.ResponseWriter, r *http.Request) {
	s.Lock()
	q := r.URL.Query()
	if !s.phoneCanLocked(r, "filter") {
		q = url.Values{}
	}
	evs := s.filter(q, 0, 100000)
	names := map[string]string{}
	for id, d := range s.cfg.Devices {
		names[id] = d.Name
	}
	s.Unlock()
	safe := func(v string) string { // spreadsheet formula injection
		if v != "" && strings.ContainsAny(v[:1], "=+-@\t\r") {
			return "'" + v
		}
		return v
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="printaudit-events.csv"`)
	w.Write([]byte("\xef\xbb\xbf"))
	c := csv.NewWriter(w)
	c.Write([]string{"Time", "Device", "Operation", "Path", "Old path", "Source", "Certainty"})
	for _, e := range evs {
		c.Write([]string{time.Unix(e.Time, 0).Format("2006-01-02 15:04:05"), safe(names[e.Device]), labelsEN[e.Kind], safe(e.Path), safe(e.OldPath), safe(e.SourceName), e.Certainty})
	}
	c.Flush()
}

func (s *store) devicesH(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID, Action, Name, Color string }
	if r.Method != "POST" || !body(r, &in) || len(in.Name) > 80 || in.Color != "" && !colorRe.MatchString(in.Color) {
		reply(w, 400, nil)
		return
	}
	s.Lock()
	defer s.Unlock()
	newCode := func(d *Device) {
		n, _ := rand.Int(rand.Reader, big.NewInt(1000000))
		d.Code, d.CodeExp, d.State = fmt.Sprintf("%06d", n.Int64()), time.Now().Add(15*time.Minute).Unix(), "pending"
	}
	name := ""
	switch d := s.cfg.Devices[in.ID]; {
	case in.Action == "add":
		if strings.TrimSpace(in.Name) == "" || in.Color == "" {
			errc(w, 400, "name_color")
			return
		}
		d = &Device{ID: token(6), Name: strings.TrimSpace(in.Name), Color: in.Color}
		newCode(d)
		s.cfg.Devices[d.ID], name = d, d.Name
	case d == nil:
		reply(w, 404, nil)
		return
	case in.Action == "edit":
		if strings.TrimSpace(in.Name) != "" {
			d.Name = strings.TrimSpace(in.Name)
		}
		if in.Color != "" {
			d.Color = in.Color
		}
		name = d.Name
	case in.Action == "archive" && d.State == "active":
		d.State, name = "archived", d.Name
	case in.Action == "restore" && d.State == "archived":
		d.State, name = "active", d.Name
	case in.Action == "newcode" && (d.State == "pending" || d.TokenHash == ""):
		newCode(d)
		name = d.Name
	case in.Action == "remove": // revokes the token; saved events stay on disk
		d.State, d.TokenHash, d.Code, name = "removed", "", "", d.Name
	default:
		reply(w, 400, nil)
		return
	}
	if s.saveCfg() != nil {
		reply(w, 500, nil)
		return
	}
	s.audit(ipOf(r), "device_"+in.Action, name)
	reply(w, 200, map[string]bool{"ok": true})
}

func (s *store) settingsH(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Colors                  map[string]string
		Alert                   map[string]bool
		Retention               int
		TgToken, TgChat         string
		OldPass, NewPass        string
		OfflineAlert            *bool
		RemoteManage            *bool
		AlertTg                 map[string]bool
		Preview                 *bool
		PreviewMaxMB, PurgeDays *int
		Lang                    string
		NewRecovery             bool
	}
	if r.Method != "POST" || !body(r, &in) {
		reply(w, 400, nil)
		return
	}
	s.Lock()
	defer s.Unlock()
	for k, c := range in.Colors {
		if defColors[k] != "" && colorRe.MatchString(c) {
			s.cfg.Colors[k] = c
		}
	}
	if in.Alert != nil {
		s.cfg.Alert = map[string]bool{}
		for k, v := range in.Alert {
			if defColors[k] != "" {
				s.cfg.Alert[k] = v
			}
		}
	}
	if in.AlertTg != nil {
		s.cfg.AlertTg = map[string]bool{}
		for k, v := range in.AlertTg {
			if defColors[k] != "" {
				s.cfg.AlertTg[k] = v
			}
		}
	}
	if in.Preview != nil {
		s.cfg.PreviewOff = !*in.Preview
	}
	if in.PreviewMaxMB != nil && *in.PreviewMaxMB >= 1 && *in.PreviewMaxMB <= 5000 {
		s.cfg.PreviewMaxMB = *in.PreviewMaxMB
	}
	if in.PurgeDays != nil && *in.PurgeDays >= 0 && *in.PurgeDays <= 36500 {
		s.cfg.PurgeDays = *in.PurgeDays
	}
	if in.Retention >= 1 && in.Retention <= 3650 {
		s.cfg.RetentionDays = in.Retention
	}
	if v := strings.TrimSpace(in.TgToken); v != "" {
		s.cfg.TgToken = v
	}
	if v := strings.TrimSpace(in.TgChat); v != "" {
		s.cfg.TgChat = v
	}
	if in.OfflineAlert != nil {
		s.cfg.OfflineAlert = *in.OfflineAlert
	}
	if in.RemoteManage != nil && r.TLS == nil { // only the desktop window can allow management from the phone
		s.cfg.RemoteManage = *in.RemoteManage
	}
	if in.Lang == "ar" || in.Lang == "en" {
		s.cfg.Lang = in.Lang
	}
	out := map[string]any{"ok": true}
	if in.NewPass != "" || in.NewRecovery {
		if !checkPW(s.cfg.PassHash, in.OldPass) {
			errc(w, 400, "bad_password")
			return
		}
		if in.NewPass != "" {
			if len(in.NewPass) < 10 {
				errc(w, 400, "short_password")
				return
			}
			s.cfg.PassHash = hashPW(in.NewPass)
			keep, _ := r.Cookie("pa_session")
			s.phoneSessions = map[string]phoneSession{}
			for k := range s.sess { // other sessions are signed out
				if keep == nil || k != keep.Value {
					delete(s.sess, k)
				}
			}
			s.audit(ipOf(r), "password_change", "")
		}
		if in.NewRecovery {
			k := token(16)
			s.cfg.RecoveryHash, out["newKey"] = hashPW(k), k
			s.audit(ipOf(r), "recovery_key_renewed", "")
		}
	}
	if s.saveCfg() != nil {
		reply(w, 500, nil)
		return
	}
	s.audit(ipOf(r), "settings", "")
	reply(w, 200, out)
}

// brand: the place name and logo shown on top (public, so the login page can show it)
func (s *store) brandH(w http.ResponseWriter, r *http.Request) {
	logo := filepath.Join(s.dir, "logo.png")
	if r.Method == "GET" {
		s.Lock()
		name := s.cfg.BrandName
		s.Unlock()
		st, err := os.Stat(logo)
		bg, bgErr := os.Stat(filepath.Join(s.dir, "background.jpg"))
		var bgv int64
		if bgErr == nil {
			bgv = bg.ModTime().Unix()
		}
		reply(w, 200, map[string]any{"name": name, "bg": bgv, "logo": err == nil, "v": func() int64 {
			if err == nil {
				return st.ModTime().Unix()
			}
			return 0
		}()})
		return
	}
	var in struct {
		Name                         *string
		Logo, Background             string
		RemoveLogo, RemoveBackground bool
	}
	if !s.session(r) || r.Header.Get("X-PA") != "1" {
		reply(w, 401, nil)
		return
	}
	s.Lock()
	ro := r.TLS != nil && !s.phoneCanLocked(r, "settings")
	s.Unlock()
	if ro {
		errc(w, 403, "read_only")
		return
	}
	if !body(r, &in) {
		reply(w, 400, nil)
		return
	}
	s.Lock()
	defer s.Unlock()
	if in.Name != nil && len([]rune(*in.Name)) <= 60 {
		s.cfg.BrandName = strings.TrimSpace(*in.Name)
	}
	if in.RemoveLogo {
		os.Remove(logo)
	}
	if in.Logo != "" {
		b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(in.Logo, "data:image/png;base64,"))
		if err != nil || len(b) > 1500000 || len(b) < 8 || string(b[1:4]) != "PNG" {
			errc(w, 400, "bad_logo")
			return
		}
		os.WriteFile(logo, b, 0600)
	}
	if in.RemoveBackground {
		os.Remove(filepath.Join(s.dir, "background.jpg"))
	}
	if in.Background != "" {
		b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(in.Background, "data:image/jpeg;base64,"))
		if err != nil || len(b) > 1500000 || len(b) < 3 || b[0] != 0xff || b[1] != 0xd8 {
			errc(w, 400, "bad_logo")
			return
		}
		os.WriteFile(filepath.Join(s.dir, "background.jpg"), b, 0600)
	}
	s.saveCfg()
	s.audit(ipOf(r), "brand_change", s.cfg.BrandName)
	reply(w, 200, map[string]bool{"ok": true})
}

func (s *store) handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/api/pair", s.pairH)
	m.HandleFunc("/api/events", s.ingest)
	m.HandleFunc("/api/login", s.loginH)
	m.HandleFunc("/api/brand", s.brandH)
	guard := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !s.session(r) || r.Method == "POST" && r.Header.Get("X-PA") != "1" {
				reply(w, 401, nil)
				return
			}
			h(w, r)
		}
	}
	mgmt := guard
	m.HandleFunc("/api/phones", guard(s.phonesH))
	m.HandleFunc("/api/stress", mgmt(s.stressH))
	m.HandleFunc("/api/testnotify", mgmt(func(w http.ResponseWriter, r *http.Request) {
		s.Lock()
		s.extra = append(s.extra, map[string]string{"ar": "إشعار تجريبي من PrintAudit", "en": "PrintAudit test notification"}[s.cfg.Lang])
		s.Unlock()
		reply(w, 200, map[string]bool{"ok": true})
	}))
	m.HandleFunc("/api/data", guard(s.data))
	m.HandleFunc("/api/eventcontents", guard(s.eventContents))
	m.HandleFunc("/api/tg", mgmt(s.tgH))
	m.HandleFunc("/api/reset", guard(s.resetH))
	m.HandleFunc("/api/signout-all", mgmt(s.signoutH))
	m.HandleFunc("/bg", s.picture("background.jpg", "image/jpeg"))
	m.HandleFunc("/api/thumb", guard(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		b, err := os.ReadFile(s.thumbPath(id))
		if !idRe.MatchString(id) || err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, max-age=86400")
		w.Write(b)
	}))
	m.HandleFunc("/api/storage", guard(func(w http.ResponseWriter, r *http.Request) {
		s.Lock()
		n := len(s.events)
		s.Unlock()
		ab, _ := dirSize(filepath.Join(s.dir, "archive"))
		tb, tn := dirSize(filepath.Join(s.dir, "thumbs"))
		reply(w, 200, map[string]int64{"events": int64(n), "archiveBytes": ab, "thumbBytes": tb, "thumbs": tn})
	}))
	m.HandleFunc("/api/purge", mgmt(s.purgeH))
	m.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		s.Lock()
		name := orDefault(s.cfg.BrandName, "PrintAudit")
		s.Unlock()
		w.Header().Set("Content-Type", "application/manifest+json")
		json.NewEncoder(w).Encode(map[string]any{"name": name, "short_name": name, "start_url": "/", "display": "standalone", "background_color": "#0f141a", "theme_color": "#0f141a",
			"icons": []map[string]string{{"src": "/icon-192.png", "sizes": "192x192", "type": "image/png"}, {"src": "/icon-512.png", "sizes": "512x512", "type": "image/png"}}})
	})
	m.HandleFunc("/api/export", guard(s.export))
	m.HandleFunc("/api/devices", mgmt(s.devicesH))
	m.HandleFunc("/api/settings", mgmt(s.settingsH))
	m.HandleFunc("/api/security", guard(func(w http.ResponseWriter, r *http.Request) {
		s.Lock()
		bad := s.integrity
		s.Unlock()
		reply(w, 200, map[string]any{"log": s.readAudit(), "integrity": bad})
	}))
	m.HandleFunc("/api/logout", guard(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("pa_session"); err == nil {
			s.Lock()
			delete(s.sess, c.Value)
			delete(s.phoneSessions, c.Value)
			s.Unlock()
		}
		s.audit(ipOf(r), "logout", "")
		reply(w, 200, nil)
	}))
	file := func(name, mime string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, _ := web.ReadFile("web/" + name)
			w.Header().Set("Content-Type", mime)
			w.Write(b)
		}
	}
	m.HandleFunc("/login", file("login.html", "text/html; charset=utf-8"))
	m.HandleFunc("/app.js", file("app.js", "text/javascript; charset=utf-8"))
	m.HandleFunc("/style.css", file("style.css", "text/css; charset=utf-8"))
	m.HandleFunc("/icon-192.png", s.iconH(192))
	m.HandleFunc("/icon-512.png", s.iconH(512))
	m.HandleFunc("/logo", func(w http.ResponseWriter, r *http.Request) {
		b, err := os.ReadFile(filepath.Join(s.dir, "logo.png"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(b)
	})
	app := file("app.html", "text/html; charset=utf-8")
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
		} else if !s.session(r) {
			http.Redirect(w, r, "/login", 302)
		} else {
			app(w, r)
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if r.TLS != nil {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		if !s.phoneRoute(w, r) {
			return
		}
		m.ServeHTTP(w, r)
	})
}

// loopbackOnly blocks DNS-rebinding: the desktop window must use its own host name.
func loopbackOnly(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "localhost:8081" && r.Host != "127.0.0.1:8081" {
			http.Error(w, "forbidden", 403)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// archive moves events older than the retention period to monthly files; nothing is deleted.
func (s *store) archive() {
	s.Lock()
	defer s.Unlock()
	cut := time.Now().AddDate(0, 0, -s.cfg.RetentionDays).Unix()
	var keep, old []Event
	months := map[string][]Event{}
	for _, e := range s.events {
		if e.Received < cut {
			k := time.Unix(e.Received, 0).Format("2006-01")
			months[k], old = append(months[k], e), append(old, e)
		} else {
			keep = append(keep, e)
		}
	}
	if len(months) == 0 {
		return
	}
	os.MkdirAll(filepath.Join(s.dir, "archive"), 0700)
	for k, list := range months {
		f, err := os.OpenFile(filepath.Join(s.dir, "archive", "events-"+k+".jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			return
		}
		for _, e := range list {
			b, _ := json.Marshal(e)
			f.Write(append(b, '\n'))
		}
		err = f.Sync()
		f.Close()
		if err != nil {
			return
		}
	}
	if s.writeEvents(keep) {
		s.events = keep
		for i := len(old) - 1; i >= 0; i-- {
			if old[i].Hash != "" {
				s.cfg.Anchor = old[i].Hash
				break
			}
		}
		s.saveCfg()
	}
}

// notify groups alerts: one balloon (and one Telegram message) every 10 seconds at most, each channel with its own list.
func (s *store) notify() {
	for range time.Tick(10 * time.Second) {
		s.Lock()
		p, ptg, cfg, extra := s.pending, s.pendingTg, s.cfg, s.extra
		s.pending, s.pendingTg, s.extra = nil, nil, nil
		names := map[string]string{}
		now := time.Now().Unix()
		for id, d := range s.cfg.Devices {
			names[id] = d.Name
			on := d.State == "active" && now-d.Seen < 300
			if was, known := s.online[id]; d.State == "active" && known && was && !on && cfg.OfflineAlert {
				extra = append(extra, map[string]string{"ar": "انقطع الاتصال بالجهاز: ", "en": "Device went offline: "}[cfg.Lang]+d.Name)
			}
			s.online[id] = on
		}
		s.Unlock()
		lb := labels
		if cfg.Lang == "en" {
			lb = labelsEN
		}
		sum := func(list []Event) []string {
			if len(list) == 0 {
				return nil
			}
			e := list[len(list)-1]
			m := fmt.Sprintf("%s: %s — %s", lb[e.Kind], filepath.Base(strings.ReplaceAll(e.Path, `\`, "/")), names[e.Device])
			if len(list) > 1 {
				m += fmt.Sprintf(map[string]string{"ar": " (+%d أخرى)", "en": " (+%d more)"}[cfg.Lang], len(list)-1)
			}
			return []string{m}
		}
		win, tg := append(sum(p), extra...), append(sum(ptg), extra...)
		for _, msg := range win {
			go ps(`Add-Type -AssemblyName System.Windows.Forms,System.Drawing
$n=New-Object Windows.Forms.NotifyIcon; $n.Icon=[Drawing.SystemIcons]::Warning; $n.Visible=$true
$n.ShowBalloonTip(8000,$env:PA_TITLE,$env:PA_MSG,'Warning'); Start-Sleep 9; $n.Dispose()`, "PA_MSG="+msg, "PA_TITLE="+orDefault(cfg.BrandName, "PrintAudit"))
		}
		if cfg.TgToken != "" {
			for _, msg := range tg {
				c := http.Client{Timeout: 10 * time.Second}
				if res, err := c.PostForm(tgAPI+"/bot"+cfg.TgToken+"/sendMessage", url.Values{"chat_id": {cfg.TgChat}, "text": {msg}}); err == nil {
					res.Body.Close()
				}
			}
		}
	}
}
func orDefault(a, b string) string {
	if a == "" {
		return b
	}
	return a
}

func manager(cmd string) error {
	dir := dataDir("manager")
	cfgPath := filepath.Join(dir, "config.json")
	switch cmd {
	case "install":
		var c Config
		exists := load(cfgPath, &c) == nil
		if pw := os.Getenv("PA_PASSWORD"); !exists || len(pw) >= 10 { // first install, or a password typed in the installer
			key := token(16)
			if len(pw) < 10 {
				return fmt.Errorf("set PA_PASSWORD (10+ characters) before installing")
			}
			if !exists {
				c = Config{RetentionDays: 30}
			}
			c.PassHash, c.RecoveryHash = hashPW(pw), hashPW(key)
			if err := save(cfgPath, c); err != nil {
				return err
			}
			if f := os.Getenv("PA_KEYFILE"); f != "" {
				os.WriteFile(f, []byte("PrintAudit recovery key (keep it safe, it resets the manager password):\r\n"+key+"\r\n"), 0600)
			} else {
				fmt.Println("Recovery key (write it down, shown once):", key)
			}
		}
		if _, _, err := ensureCert(dir); err != nil {
			return err
		}
		if err := ps(firewallRule); err != nil {
			return err
		}
		if err := install("manager", managerPrincipal); err != nil {
			return err
		}
		fmt.Println("Manager is running.")
	case "upgrade": // a newer program over an existing install: keep password, devices, records and certificate
		if load(cfgPath, &Config{}) != nil {
			return fmt.Errorf("no existing manager found")
		}
		if _, _, err := ensureCert(dir); err != nil {
			return err
		}
		if err := ps(firewallRule); err != nil {
			return err
		}
		return install("manager", managerPrincipal)
	case "open":
		return openUI()
	case "uninstall":
		return ps(`Stop-ScheduledTask PrintAudit-manager -ErrorAction SilentlyContinue; Unregister-ScheduledTask PrintAudit-manager -Confirm:$false -ErrorAction SilentlyContinue; Remove-NetFirewallRule -DisplayName PrintAudit -ErrorAction SilentlyContinue`)
	case "run":
		s, err := openStore(dir)
		if err != nil {
			return err
		}
		cert, _, _ := ensureCert(dir)
		go s.notify()
		go func() {
			for {
				s.archive()
				s.Lock()
				if d := s.cfg.PurgeDays; d > 0 {
					if n := s.purge(time.Now().AddDate(0, 0, -d).Unix()); n > 0 {
						s.audit("", "purge", fmt.Sprintf("automatic, older than %d days: %d operations", d, n))
					}
				}
				s.Unlock()
				time.Sleep(time.Hour)
			}
		}()
		go (&http.Server{Addr: localAddr, Handler: loopbackOnly(s.handler()), ReadHeaderTimeout: 10 * time.Second}).ListenAndServe()
		srv := &http.Server{Addr: httpsAddr, Handler: s.handler(), ReadHeaderTimeout: 10 * time.Second,
			TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}}
		return srv.ListenAndServeTLS("", "")
	}
	return nil
}

// lanIPs lists addresses other devices can use: the local network, and Tailscale (100.64.0.0/10) for the phone on mobile data.
func lanIPs() []string {
	var out []string
	as, _ := net.InterfaceAddrs()
	_, cgnat, _ := net.ParseCIDR("100.64.0.0/10")
	for _, a := range as {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && (n.IP.IsPrivate() || cgnat.Contains(n.IP)) {
			out = append(out, n.IP.String())
		}
	}
	return out
}

func listening() bool {
	c, err := net.DialTimeout("tcp", "127.0.0.1:8081", time.Second)
	if err == nil {
		c.Close()
	}
	return err == nil
}

// openUI starts the manager if needed, then opens its own application window
// (Edge or Chrome in app mode: no tabs, no address bar, separate taskbar entry).
func openUI() error {
	if !listening() {
		ps(`Start-ScheduledTask PrintAudit-manager`)
		for i := 0; i < 24 && !listening(); i++ {
			time.Sleep(500 * time.Millisecond)
		}
	}
	const addr = "http://localhost:8081/"
	pf, pf86 := os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")
	for _, p := range []string{
		filepath.Join(pf86, `Microsoft\Edge\Application\msedge.exe`), filepath.Join(pf, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(pf, `Google\Chrome\Application\chrome.exe`), filepath.Join(pf86, `Google\Chrome\Application\chrome.exe`),
	} {
		if _, err := os.Stat(p); err == nil {
			profile := filepath.Join(os.Getenv("LOCALAPPDATA"), "PrintAudit", "ui")
			os.MkdirAll(profile, 0700)
			c := exec.Command(p, "--app="+addr, "--user-data-dir="+profile, "--start-maximized", "--autoplay-policy=no-user-gesture-required", "--no-first-run", "--no-default-browser-check")
			if e := c.Start(); e != nil {
				return e
			}
			launchBrandWindow(c.Process.Pid, profile)
			return nil
		}
	}
	return ps(`Start-Process 'http://localhost:8081/'`)
}

func dirSize(dir string) (bytes, files int64) {
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if i, e := d.Info(); e == nil {
				bytes += i.Size()
				files++
			}
		}
		return nil
	})
	return
}

// writeEvents replaces the live log with keep (atomically).
func (s *store) writeEvents(keep []Event) bool {
	p := filepath.Join(s.dir, "events.jsonl")
	f, err := os.OpenFile(p+".tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return false
	}
	bw := bufio.NewWriterSize(f, 256<<10)
	enc := json.NewEncoder(bw)
	for _, e := range keep {
		if err = enc.Encode(e); err != nil {
			f.Close()
			return false
		}
	}
	err = bw.Flush()
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	return err == nil && ce == nil && os.Rename(p+".tmp", p) == nil
}

// purge permanently removes operations received before cut (and their previews), from the live log and whole archive months.
// Only the oldest part of the log is ever removed, so the integrity chain stays valid. Caller holds the lock.
func (s *store) purge(cut int64) int {
	var keep, gone []Event
	for _, e := range s.events {
		if e.Received < cut {
			gone = append(gone, e)
		} else {
			keep = append(keep, e)
		}
	}
	n := len(gone)
	for _, e := range gone {
		os.Remove(s.thumbPath(e.ID))
		delete(s.lateThumbs, e.ID)
	}
	if n > 0 && s.writeEvents(keep) {
		s.events = keep
		for i := len(gone) - 1; i >= 0; i-- {
			if gone[i].Hash != "" {
				s.cfg.Anchor = gone[i].Hash
				break
			}
		}
		s.saveCfg()
	}
	ents, _ := os.ReadDir(filepath.Join(s.dir, "archive"))
	for _, f := range ents {
		var y, m int
		if _, err := fmt.Sscanf(f.Name(), "events-%d-%d.jsonl", &y, &m); err != nil || !time.Date(y, time.Month(m+1), 1, 0, 0, 0, 0, time.Local).Before(time.Unix(cut, 0)) {
			continue
		}
		p := filepath.Join(s.dir, "archive", f.Name())
		if fh, err := os.Open(p); err == nil {
			sc := bufio.NewScanner(fh)
			sc.Buffer(nil, 16<<20)
			for sc.Scan() {
				var e Event
				if json.Unmarshal(sc.Bytes(), &e) == nil {
					n++
					os.Remove(s.thumbPath(e.ID))
					delete(s.lateThumbs, e.ID)
				}
			}
			fh.Close()
			os.Remove(p)
		}
	}
	return n
}

func (s *store) purgeH(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Mode, Password string
		Days           int
	}
	if r.Method != "POST" || !body(r, &in) {
		reply(w, 400, nil)
		return
	}
	s.Lock()
	defer s.Unlock()
	ip := ipOf(r)
	if s.blocked("purge"+ip, 5, time.Minute) {
		errc(w, 429, "too_many")
		return
	}
	if !checkPW(s.cfg.PassHash, in.Password) {
		s.fail("purge" + ip)
		errc(w, 400, "bad_password")
		return
	}
	var cut int64
	switch {
	case in.Mode == "all":
		cut = time.Now().Unix() + 1
	case in.Mode == "older" && in.Days >= 1:
		cut = time.Now().AddDate(0, 0, -in.Days).Unix()
	default:
		reply(w, 400, nil)
		return
	}
	n := s.purge(cut)
	s.audit(ip, "purge", fmt.Sprintf("%s %d: %d operations", in.Mode, in.Days, n))
	reply(w, 200, map[string]int{"deleted": n})
}

const firewallRule = `Remove-NetFirewallRule -DisplayName PrintAudit -ErrorAction SilentlyContinue
New-NetFirewallRule -DisplayName PrintAudit -Direction Inbound -Protocol TCP -LocalPort 8080 -RemoteAddress @('LocalSubnet','100.64.0.0/10') -Action Allow | Out-Null`

const managerPrincipal = `$u=[Security.Principal.WindowsIdentity]::GetCurrent().Name
$t=New-ScheduledTaskTrigger -AtLogOn -User $u
$p=New-ScheduledTaskPrincipal -UserId $u -LogonType Interactive -RunLevel Highest`
