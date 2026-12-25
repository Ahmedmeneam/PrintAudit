package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var tgAPI = "https://api.telegram.org" // a variable so tests can stand in for Telegram
var tgTokenRe = regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]+$`)

func (s *store) picture(name, mime string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := os.ReadFile(filepath.Join(s.dir, name))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", mime)
		w.Write(b)
	}
}

// tgCall talks to the Telegram bot API; the result is empty with an error key when it fails.
func tgCall(token, method string, args url.Values) (json.RawMessage, string) {
	c := http.Client{Timeout: 10 * time.Second}
	res, err := c.PostForm(tgAPI+"/bot"+token+"/"+method, args)
	if err != nil {
		return nil, "tg_net"
	}
	defer res.Body.Close()
	var out struct {
		OK     bool
		Result json.RawMessage
	}
	if json.NewDecoder(res.Body).Decode(&out) != nil || !out.OK {
		if res.StatusCode == 401 || res.StatusCode == 404 {
			return nil, "tg_token"
		}
		return nil, "tg_chat"
	}
	return out.Result, ""
}

// tgH guides the Telegram set-up: find the chat that wrote to the bot, connect it, or switch off.
func (s *store) tgH(w http.ResponseWriter, r *http.Request) {
	var in struct{ Action, Token, Chat string }
	if r.Method != "POST" || !body(r, &in) {
		reply(w, 400, nil)
		return
	}
	s.Lock()
	token, lang := strings.TrimSpace(in.Token), s.cfg.Lang
	if token == "" {
		token = s.cfg.TgToken
	}
	if in.Action == "off" {
		s.cfg.TgToken, s.cfg.TgChat = "", ""
		s.saveCfg()
		s.audit(ipOf(r), "telegram_change", "off")
		s.Unlock()
		reply(w, 200, map[string]bool{"ok": true})
		return
	}
	s.Unlock()
	if !tgTokenRe.MatchString(token) {
		errc(w, 400, "tg_token")
		return
	}
	switch in.Action {
	case "find":
		res, e := tgCall(token, "getUpdates", nil)
		if e != "" {
			errc(w, 400, e)
			return
		}
		var ups []struct {
			Message struct {
				Chat struct {
					ID              int64
					Title, Username string
					First           string `json:"first_name"`
				}
			}
		}
		json.Unmarshal(res, &ups)
		chats, seen := []map[string]string{}, map[int64]bool{}
		for _, u := range ups {
			c := u.Message.Chat
			if c.ID != 0 && !seen[c.ID] {
				seen[c.ID] = true
				chats = append(chats, map[string]string{"id": strconv.FormatInt(c.ID, 10), "name": orDefault(c.Title, orDefault(c.First, c.Username))})
			}
		}
		reply(w, 200, map[string]any{"chats": chats})
	case "connect": // saved only after a test message really arrives
		chat := strings.TrimSpace(in.Chat)
		msg := map[string]string{"ar": "✅ تم ربط PrintAudit. ستصلك الإشعارات هنا.", "en": "✅ PrintAudit is connected. Alerts will arrive here."}[lang]
		if _, e := tgCall(token, "sendMessage", url.Values{"chat_id": {chat}, "text": {msg}}); e != "" {
			errc(w, 400, e)
			return
		}
		s.Lock()
		s.cfg.TgToken, s.cfg.TgChat = token, chat
		s.saveCfg()
		s.audit(ipOf(r), "telegram_change", "on")
		s.Unlock()
		reply(w, 200, map[string]bool{"ok": true})
	default:
		reply(w, 400, nil)
	}
}

// signoutH ends every other session, e.g. after a phone is lost.
func (s *store) signoutH(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		reply(w, 400, nil)
		return
	}
	c, _ := r.Cookie("pa_session")
	s.Lock()
	s.sess = map[string]time.Time{c.Value: s.sess[c.Value]}
	s.phoneSessions = map[string]phoneSession{}
	s.Unlock()
	s.audit(ipOf(r), "signout_all", "")
	reply(w, 200, map[string]bool{"ok": true})
}

// resetH returns the program to a fresh install. Only at the manager computer itself, with the
// current password, a typed confirmation and a new password.
func (s *store) resetH(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password, New, Confirm string }
	ip := ipOf(r)
	if r.TLS != nil || !net.ParseIP(ip).IsLoopback() {
		errc(w, 403, "local_only")
		return
	}
	if r.Method != "POST" || !body(r, &in) {
		reply(w, 400, nil)
		return
	}
	s.Lock()
	defer s.Unlock()
	switch {
	case s.blocked("reset"+ip, 3, 10*time.Minute):
		errc(w, 429, "too_many")
		return
	case !checkPW(s.cfg.PassHash, in.Password):
		s.fail("reset" + ip)
		s.audit(ip, "reset_refused", "")
		errc(w, 400, "bad_password")
		return
	case in.Confirm != "إعادة ضبط المصنع" && in.Confirm != "FACTORY RESET":
		errc(w, 400, "bad_confirm")
		return
	case len(in.New) < 10:
		errc(w, 400, "short_password")
		return
	}
	key, lang := token(16), s.cfg.Lang
	cfg := Config{PassHash: hashPW(in.New), RecoveryHash: hashPW(key), Lang: lang}
	for _, n := range []string{"events.jsonl", "archive", "thumbs", "logo.png", "background.jpg"} {
		if err := os.RemoveAll(filepath.Join(s.dir, n)); err != nil {
			reply(w, 500, nil)
			return
		}
	}
	s.alock.Lock()
	os.Remove(filepath.Join(s.dir, "security.jsonl"))
	s.alock.Unlock()
	s.cfg = cfg
	s.phoneSessions = map[string]phoneSession{}
	s.defaults()
	// only this window stays signed in, long enough to show the new recovery key
	c, _ := r.Cookie("pa_session")
	s.lateThumbs = map[string]bool{}
	s.events, s.ids, s.sess = nil, map[string]bool{}, map[string]time.Time{c.Value: time.Now().Add(10 * time.Minute)}
	s.pending, s.pendingTg, s.extra, s.online, s.integrity = nil, nil, nil, map[string]bool{}, ""
	if s.saveCfg() != nil {
		reply(w, 500, nil)
		return
	}
	s.audit(ip, "factory_reset", "")
	reply(w, 200, map[string]string{"newKey": key})
}
