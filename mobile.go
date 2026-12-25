package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

var phonePermissions = []string{"dashboard", "operations", "previews", "filter", "export", "device_add", "device_edit", "device_remove", "settings", "notifications", "telegram", "purge", "password", "security"}

type Phone struct {
	ID, Name              string
	CodeHash, BrowserHash string `json:",omitempty"`
	PassHash              string `json:",omitempty"` // phone password, chosen once at pairing
	Allowed               bool
	Permissions           map[string]bool
	Seen                  int64
}
type phoneSession struct {
	ID  string
	Exp time.Time
}

func (s *store) phoneForLocked(r *http.Request) *Phone {
	if r.TLS == nil {
		return nil
	}
	c, e := r.Cookie("pa_session")
	if e != nil {
		return nil
	}
	v, ok := s.phoneSessions[c.Value]
	if !ok || time.Now().After(v.Exp) {
		delete(s.phoneSessions, c.Value)
		return nil
	}
	p := s.cfg.Phones[v.ID]
	if p == nil || !p.Allowed {
		return nil
	}
	b, e := r.Cookie("pa_phone")
	if e != nil || !eq(sum(b.Value), p.BrowserHash) {
		return nil
	}
	return p
}
func (s *store) phoneCanLocked(r *http.Request, k string) bool {
	if r.TLS == nil {
		return true
	}
	p := s.phoneForLocked(r)
	return p != nil && p.Permissions[k]
}
func (s *store) phoneCan(r *http.Request, k string) bool {
	s.Lock()
	defer s.Unlock()
	return s.phoneCanLocked(r, k)
}

// ownPhoneLocked returns the registration this browser was paired with.
func (s *store) ownPhoneLocked(r *http.Request) *Phone {
	c, e := r.Cookie("pa_phone")
	if e != nil {
		return nil
	}
	for _, p := range s.cfg.Phones {
		if p.BrowserHash != "" && eq(sum(c.Value), p.BrowserHash) {
			return p
		}
	}
	return nil
}

// phoneLogin accepts the one-time pairing code (with a new password) the first
// time, then only that password, until the manager renews or removes the phone.
func (s *store) phoneLogin(w http.ResponseWriter, r *http.Request, input, newPass string) {
	s.Lock()
	defer s.Unlock()
	ip := ipOf(r)
	if s.blocked("phone"+ip, 5, time.Minute) {
		errc(w, 429, "too_many")
		return
	}
	own := s.ownPhoneLocked(r)
	var p *Phone
	if code := strings.TrimSpace(input); len(code) == 32 {
		for _, v := range s.cfg.Phones {
			if v.Allowed && v.CodeHash != "" && eq(v.CodeHash, sum(code)) {
				p = v
				break
			}
		}
	}
	secret := ""
	if p != nil { // pairing
		if p.BrowserHash != "" && p != own {
			s.fail("phone" + ip)
			errc(w, 401, "phone_bound")
			return
		}
		if n := len([]rune(newPass)); n < 6 || n > 128 {
			errc(w, 400, "phone_newpass")
			return
		}
		before := *p
		secret = token(32)
		p.BrowserHash, p.PassHash, p.CodeHash = sum(secret), hashPW(newPass), ""
		if s.saveCfg() != nil {
			*p = before
			errc(w, 500, "fail")
			return
		}
	} else if own != nil && own.Allowed && own.PassHash != "" && checkPW(own.PassHash, input) {
		p = own
		c, _ := r.Cookie("pa_phone")
		secret = c.Value
	} else {
		s.fail("phone" + ip)
		s.audit(ip, "phone_login_fail", "")
		errc(w, 401, "phone_code")
		return
	}
	// Renewed on every login so a phone in regular use stays paired.
	http.SetCookie(w, &http.Cookie{Name: "pa_phone", Value: secret, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode, MaxAge: 31536000})
	if s.phoneSessions == nil {
		s.phoneSessions = map[string]phoneSession{}
	}
	for k, v := range s.phoneSessions {
		if v.ID == p.ID || time.Now().After(v.Exp) {
			delete(s.phoneSessions, k)
		}
	}
	t := token(32)
	s.phoneSessions[t] = phoneSession{p.ID, time.Now().Add(8 * time.Hour)}
	p.Seen = time.Now().Unix()
	http.SetCookie(w, &http.Cookie{Name: "pa_session", Value: t, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
	s.audit(ip, "phone_login", p.Name)
	reply(w, 200, map[string]bool{"ok": true})
}
func (s *store) phonesH(w http.ResponseWriter, r *http.Request) {
	if r.TLS != nil {
		errc(w, 403, "local_only")
		return
	}
	s.Lock()
	defer s.Unlock()
	if r.Method == "GET" {
		type item struct {
			ID, Name                string
			Allowed, Paired, Online bool
			Permissions             map[string]bool
			Seen                    int64
		}
		out := []item{}
		for _, p := range s.cfg.Phones {
			active := false
			for _, sess := range s.phoneSessions {
				if sess.ID == p.ID && time.Now().Before(sess.Exp) {
					active = true
					break
				}
			}
			out = append(out, item{p.ID, p.Name, p.Allowed, p.BrowserHash != "", p.Allowed && active && p.Seen > time.Now().Unix()-25, p.Permissions, p.Seen})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
		reply(w, 200, map[string]any{"phones": out, "limit": s.cfg.PhoneLimit})
		return
	}
	var in struct {
		Action, ID, Name string
		Limit            int
		Allowed          bool
		Permissions      map[string]bool
	}
	if r.Method != "POST" || !body(r, &in) {
		errc(w, 400, "fail")
		return
	}
	// Stage changes, commit atomically, and roll back in-memory state on failure.
	old := s.cfg.Phones
	oldLimit := s.cfg.PhoneLimit
	next := map[string]*Phone{}
	for k, v := range old {
		cp := *v
		next[k] = &cp
	}
	s.cfg.Phones = next
	p := next[in.ID]
	out := map[string]any{"ok": true}
	revoke := ""
	valid := true
	switch in.Action {
	case "limit":
		if in.Limit < 0 || in.Limit > 100 || in.Limit != 0 && len(next) > in.Limit {
			valid = false
		} else {
			s.cfg.PhoneLimit = in.Limit
		}
	case "add":
		if len(next) >= 100 || s.cfg.PhoneLimit > 0 && len(next) >= s.cfg.PhoneLimit || strings.TrimSpace(in.Name) == "" || len([]rune(in.Name)) > 80 {
			valid = false
			break
		}
		code := token(16)
		p = &Phone{ID: token(12), Name: strings.TrimSpace(in.Name), Allowed: true, CodeHash: sum(code), Permissions: map[string]bool{"dashboard": true, "operations": true, "previews": true, "filter": true}}
		next[p.ID] = p
		out["code"] = code
	case "edit":
		if p == nil || strings.TrimSpace(in.Name) == "" || len([]rune(in.Name)) > 80 {
			valid = false
			break
		}
		p.Name = strings.TrimSpace(in.Name)
		p.Allowed = in.Allowed
		p.Permissions = map[string]bool{}
		for _, k := range phonePermissions {
			p.Permissions[k] = in.Permissions[k]
		}
		if !p.Allowed {
			revoke = p.ID
		}
	case "renew":
		if p == nil {
			valid = false
			break
		}
		code := token(16)
		p.CodeHash = sum(code)
		p.BrowserHash = ""
		p.PassHash = ""
		p.Seen = 0
		revoke = p.ID
		out["code"] = code
	case "remove":
		if p == nil {
			valid = false
			break
		}
		delete(next, in.ID)
		revoke = in.ID
	default:
		valid = false
	}
	if !valid || s.saveCfg() != nil {
		s.cfg.Phones = old
		s.cfg.PhoneLimit = oldLimit
		errc(w, 400, "phone_limit_or_invalid")
		return
	}
	if revoke != "" {
		for k, v := range s.phoneSessions {
			if v.ID == revoke {
				delete(s.phoneSessions, k)
			}
		}
	}
	s.audit(ipOf(r), "phone_"+in.Action, in.ID)
	reply(w, 200, out)
}

// All sensitive actions are authorized on the manager, not by CSS or browser state.
func (s *store) phoneRoute(w http.ResponseWriter, r *http.Request) bool {
	if r.TLS == nil {
		return true
	}
	path := r.URL.Path
	if path == "/api/pair" || path == "/api/events" || path == "/api/login" || path == "/api/logout" || path == "/api/data" || path == "/api/brand" && r.Method == "GET" || !strings.HasPrefix(path, "/api/") {
		return true
	}
	s.Lock()
	p := s.phoneForLocked(r)
	s.Unlock()
	if p == nil {
		errc(w, 401, "phone_code")
		return false
	}
	need := ""
	switch path {
	case "/api/eventcontents":
		need = "operations"
	case "/api/thumb":
		if !s.phoneCan(r, "operations") {
			errc(w, 403, "read_only")
			return false
		}
		need = "previews"
	case "/api/export":
		if !s.phoneCan(r, "operations") {
			errc(w, 403, "read_only")
			return false
		}
		need = "export"
	case "/api/security":
		need = "security"
	case "/api/storage":
		need = "purge"
	case "/api/purge":
		need = "purge"
	case "/api/tg":
		need = "telegram"
	case "/api/testnotify":
		need = "notifications"
	case "/api/brand":
		need = "settings"
	case "/api/devices", "/api/settings":
		if r.Method != "POST" {
			errc(w, 403, "read_only")
			return false
		}
		b, e := io.ReadAll(io.LimitReader(r.Body, (2<<20)+1))
		if e != nil || len(b) > 2<<20 {
			errc(w, 400, "fail")
			return false
		}
		r.Body = io.NopCloser(bytes.NewReader(b))
		var fields map[string]json.RawMessage
		if json.Unmarshal(b, &fields) != nil || fields == nil {
			errc(w, 400, "fail")
			return false
		}
		if path == "/api/devices" {
			var v struct{ Action string }
			json.Unmarshal(b, &v)
			switch v.Action {
			case "add":
				need = "device_add"
			case "edit", "archive", "restore", "newcode":
				need = "device_edit"
			case "remove":
				need = "device_remove"
			default:
				need = "!"
			}
		} else {
			for k := range fields {
				perm := "!"
				switch strings.ToLower(k) {
				case "colors", "retention", "preview", "previewmaxmb", "lang":
					perm = "settings"
				case "purgedays":
					perm = "purge"
				case "alert", "alerttg", "offlinealert":
					perm = "notifications"
				case "oldpass", "newpass":
					perm = "password"
				}
				if !s.phoneCan(r, perm) {
					errc(w, 403, "read_only")
					return false
				}
			}
			return true
		}
	default:
		need = "!"
	}
	if !s.phoneCan(r, need) {
		errc(w, 403, "read_only")
		return false
	}
	return true
}
