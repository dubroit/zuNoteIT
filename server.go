package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

const maxNoteBytes = 1 << 20 // 1 MiB

type Server struct {
	token    string
	port     int
	store    *Store
	hub      *Hub
	maxBytes int64
	cookie   string
	fixedIPs []string                      // set by --ip; overrides auto-detection
	onUpload func(name string, size int64) // called after another device sends a file

	sigMu   sync.Mutex
	lastSig string
}

func NewServer(token string, port int, store *Store, maxBytes int64) *Server {
	return &Server{token: token, port: port, store: store, hub: NewHub(), maxBytes: maxBytes,
		cookie: "zunoteit_" + strconv.Itoa(port)}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/app.js", s.static("web/app.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("/style.css", s.static("web/style.css", "text/css; charset=utf-8"))
	mux.HandleFunc("/icon.svg", s.static("web/icon.svg", "image/svg+xml"))
	mux.HandleFunc("/apple-touch-icon.png", s.static("web/apple-touch-icon.png", "image/png"))
	mux.HandleFunc("/icon-192.png", s.static("web/icon-192.png", "image/png"))
	mux.HandleFunc("/icon-512.png", s.static("web/icon-512.png", "image/png"))
	mux.HandleFunc("/manifest.webmanifest", s.handleManifest)
	mux.HandleFunc("/api/state", s.api(s.handleState))
	mux.HandleFunc("/api/events", s.api(s.handleEvents))
	mux.HandleFunc("/api/note", s.api(s.handleNote))
	mux.HandleFunc("/api/files", s.api(s.handleFiles))
	mux.HandleFunc("/api/qr.svg", s.api(s.handleQR))
	mux.HandleFunc("/api/open-folder", s.api(s.handleOpenFolder))
	mux.HandleFunc("/f/", s.handleDownload)
	return s.secure(mux)
}

// ---- middleware ----

func hostAllowed(h string) bool {
	host := h
	if hh, _, err := net.SplitHostPort(h); err == nil {
		host = hh
	}
	host = strings.Trim(host, "[]")
	if net.ParseIP(host) != nil {
		return true
	}
	host = strings.ToLower(host)
	return host == "localhost" || !strings.Contains(host, ".") ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".lan") || strings.HasSuffix(host, ".home")
}

// secure rejects requests whose Host header is not an address on this network
// (defence against DNS rebinding) and adds hardening headers.
func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hostAllowed(r.Host) {
			http.Error(w, "unexpected host", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) tokenEq(v string) bool {
	return v != "" && subtle.ConstantTimeCompare([]byte(v), []byte(s.token)) == 1
}

func (s *Server) cookieOK(r *http.Request) bool {
	c, err := r.Cookie(s.cookie)
	return err == nil && s.tokenEq(c.Value)
}

func (s *Server) setCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: s.cookie, Value: s.token, Path: "/", MaxAge: 365 * 24 * 3600,
		HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	u, err := url.Parse(o)
	return err == nil && u.Host == r.Host
}

// api protects JSON endpoints: cookie auth, and for anything that changes
// state a custom header (which forces a CORS preflight) plus an Origin check.
func (s *Server) api(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.cookieOK(r) {
			http.Error(w, "not paired", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if r.Header.Get("X-Zunoteit") == "" || !sameOrigin(r) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		h(w, r)
	}
}

func isLocal(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// ---- static pages ----

func (s *Server) static(path, ctype string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := fs.ReadFile(webFS, path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(b)
	}
}

const unpairedPage = `<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>zuNoteIT</title>
<style>body{font:16px/1.5 system-ui,sans-serif;max-width:30rem;margin:12vh auto;padding:0 1.25rem;color:#1c2333}
h1{font-size:1.4rem;margin:0 0 .5rem}p{margin:.4rem 0}@media(prefers-color-scheme:dark){body{background:#12151c;color:#e7eaf2}}</style>
<h1>This device is not paired</h1>
<p>Open zuNoteIT on your computer and scan the QR code it shows, or open the full link it prints (the one ending in <code>?t=…</code>).</p>`

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query().Get("t")
	ok := s.cookieOK(r)
	if s.tokenEq(q) {
		s.setCookie(w)
		ok = true
	}
	w.Header().Set("Cache-Control", "no-store")
	if !ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, unpairedPage)
		return
	}
	b, err := fs.ReadFile(webFS, "web/index.html")
	if err != nil {
		http.Error(w, "missing index", http.StatusInternalServerError)
		return
	}
	manifest := "/manifest.webmanifest"
	if s.tokenEq(q) {
		manifest += "?t=" + url.QueryEscape(s.token)
	}
	page := strings.ReplaceAll(string(b), "{{MANIFEST}}", manifest)
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; media-src 'self'; style-src 'self'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	_, _ = io.WriteString(w, page)
}

func (s *Server) handleManifest(w http.ResponseWriter, r *http.Request) {
	start := "/"
	if t := r.URL.Query().Get("t"); s.tokenEq(t) {
		start = "/?t=" + url.QueryEscape(t)
	}
	m := map[string]any{
		"name": "zuNoteIT", "short_name": "zuNoteIT", "start_url": start, "scope": "/",
		"display": "standalone", "background_color": "#12151c", "theme_color": "#12151c",
		"icons": []map[string]string{
			{"src": "/icon-192.png", "sizes": "192x192", "type": "image/png", "purpose": "any maskable"},
			{"src": "/icon-512.png", "sizes": "512x512", "type": "image/png", "purpose": "any maskable"},
			{"src": "/icon.svg", "sizes": "any", "type": "image/svg+xml"},
		},
	}
	w.Header().Set("Content-Type", "application/manifest+json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(m)
}

// ---- API ----

type stateResp struct {
	Version  string     `json:"version"`
	Hostname string     `json:"hostname"`
	Note     Note       `json:"note"`
	Files    []FileInfo `json:"files"`
	Clients  []Presence `json:"clients"`
	Local    bool       `json:"local"`
	URLs     []string   `json:"urls,omitempty"`
	Dir      string     `json:"dir,omitempty"`
}

func (s *Server) addrs() []lanAddr {
	if len(s.fixedIPs) > 0 {
		out := make([]lanAddr, 0, len(s.fixedIPs))
		for _, ip := range s.fixedIPs {
			out = append(out, lanAddr{IP: ip})
		}
		return out
	}
	return lanAddrs()
}

func (s *Server) lanURLs() []string {
	var out []string
	for _, a := range s.addrs() {
		out = append(out, fmt.Sprintf("http://%s/?t=%s", net.JoinHostPort(a.IP, strconv.Itoa(s.port)), s.token))
	}
	return out
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	files, _ := s.store.ListFiles()
	host, _ := os.Hostname()
	resp := stateResp{Version: version, Hostname: host, Note: s.store.Note(), Files: files,
		Clients: s.hub.Presence(), Local: isLocal(r)}
	if resp.Local {
		resp.URLs = s.lanURLs()
		resp.Dir = s.store.Dir()
	}
	writeJSON(w, http.StatusOK, resp)
}

func cleanLabel(v string, max int) string {
	v = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, v)
	if len([]rune(v)) > max {
		v = string([]rune(v)[:max])
	}
	return strings.TrimSpace(v)
}

func (s *Server) handleNote(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.store.Note())
	case http.MethodPut:
		var in struct {
			Text   string `json:"text"`
			Client string `json:"client"`
			Label  string `json:"label"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxNoteBytes+4096)
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			var mbe *http.MaxBytesError
			if errors.As(err, &mbe) {
				http.Error(w, "note is too long", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if len(in.Text) > maxNoteBytes {
			http.Error(w, "note is too long", http.StatusRequestEntityTooLarge)
			return
		}
		n := s.store.SetNote(in.Text, cleanLabel(in.Label, 40), cleanLabel(in.Client, 64))
		s.hub.Broadcast("note", n)
		writeJSON(w, http.StatusOK, map[string]any{"rev": n.Rev, "at": n.At})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) notifyFiles() {
	files, err := s.store.ListFiles()
	if err != nil {
		return
	}
	sig := filesSig(files)
	s.sigMu.Lock()
	changed := sig != s.lastSig
	s.lastSig = sig
	s.sigMu.Unlock()
	if changed {
		s.hub.Broadcast("files", files)
	}
}

// WatchFiles notices changes made outside the app (for example files dropped
// into the folder in Explorer or Finder) and tells every connected device.
func (s *Server) WatchFiles(stop <-chan struct{}) {
	t := time.NewTicker(1500 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			s.notifyFiles()
		}
	}
}

func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		files, _ := s.store.ListFiles()
		writeJSON(w, http.StatusOK, files)
	case http.MethodPut:
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "missing name", http.StatusBadRequest)
			return
		}
		if s.maxBytes > 0 && r.ContentLength > s.maxBytes {
			http.Error(w, "file is too large", http.StatusRequestEntityTooLarge)
			return
		}
		fi, err := s.store.Save(name, r.Body, s.maxBytes)
		if err != nil {
			if errors.Is(err, ErrTooLarge) {
				http.Error(w, "file is too large", http.StatusRequestEntityTooLarge)
			} else {
				http.Error(w, "upload failed", http.StatusBadRequest)
			}
			return
		}
		s.notifyFiles()
		if s.onUpload != nil && !isLocal(r) {
			s.onUpload(fi.Name, fi.Size)
		}
		writeJSON(w, http.StatusOK, fi)
	case http.MethodDelete:
		if r.URL.Query().Get("all") == "1" {
			n, _ := s.store.DeleteAll()
			s.notifyFiles()
			writeJSON(w, http.StatusOK, map[string]int{"deleted": n})
			return
		}
		if err := s.store.Delete(r.URL.Query().Get("name")); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				http.Error(w, "not found", http.StatusNotFound)
			} else {
				http.Error(w, "bad request", http.StatusBadRequest)
			}
			return
		}
		s.notifyFiles()
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func rfc5987(s string) string {
	var sb strings.Builder
	for _, b := range []byte(s) {
		switch {
		case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9',
			strings.IndexByte("!#$&+-.^_`|~", b) >= 0:
			sb.WriteByte(b)
		default:
			fmt.Fprintf(&sb, "%%%02X", b)
		}
	}
	return sb.String()
}

func contentDisposition(kind, name string) string {
	ascii := strings.Map(func(r rune) rune {
		if r < 32 || r > 126 || r == '"' || r == '\\' || r == '%' {
			return '_'
		}
		return r
	}, name)
	return fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, kind, ascii, rfc5987(name))
}

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.cookieOK(r) && !s.tokenEq(r.URL.Query().Get("t")) {
		http.Error(w, "not paired", http.StatusUnauthorized)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/f/")
	f, fi, err := s.store.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	h := w.Header()
	ext := strings.ToLower(filepath.Ext(name))
	disp := "attachment"
	ctype := "application/octet-stream"
	if mt, ok := safeInline[ext]; ok && r.URL.Query().Get("inline") == "1" {
		disp, ctype = "inline", mt
	}
	h.Set("Content-Type", ctype)
	h.Set("Content-Disposition", contentDisposition(disp, name))
	h.Set("Content-Security-Policy", "sandbox; default-src 'none'")
	h.Set("Cache-Control", "private, max-age=0, must-revalidate")
	http.ServeContent(w, r, name, fi.ModTime(), f)
}

func (s *Server) handleQR(w http.ResponseWriter, r *http.Request) {
	if !isLocal(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	urls := s.lanURLs()
	i, _ := strconv.Atoi(r.URL.Query().Get("i"))
	if len(urls) == 0 || i < 0 || i >= len(urls) {
		http.Error(w, "no network address found", http.StatusNotFound)
		return
	}
	q, err := newQR([]byte(urls[i]))
	if err != nil {
		http.Error(w, "cannot encode", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = io.WriteString(w, q.svg("#000000", "#ffffff"))
}

func (s *Server) handleOpenFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !isLocal(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", s.store.Dir())
	case "darwin":
		cmd = exec.Command("open", s.store.Dir())
	default:
		cmd = exec.Command("xdg-open", s.store.Dir())
	}
	if err := cmd.Start(); err != nil {
		http.Error(w, "cannot open folder", http.StatusInternalServerError)
		return
	}
	go func() { _ = cmd.Wait() }()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
