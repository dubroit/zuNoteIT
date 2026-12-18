package main

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testToken = "0123456789abcdef0123456789abcdef"

func newTestServer(t *testing.T) (*httptest.Server, *http.Client, *Server) {
	t.Helper()
	st := newTestStore(t)
	s := NewServer(testToken, 8787, st, 0)
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return ts, ts.Client(), s
}

func pair(t *testing.T, ts *httptest.Server) string {
	t.Helper()
	req, _ := http.NewRequest("GET", ts.URL+"/?t="+testToken, nil)
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("pairing failed: %d", resp.StatusCode)
	}
	for _, c := range resp.Cookies() {
		if strings.HasPrefix(c.Name, "zunoteit_") {
			return c.String()
		}
	}
	t.Fatal("no cookie set")
	return ""
}

func do(t *testing.T, ts *httptest.Server, cookie, method, path, body string, hdr map[string]string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
	if cookie != "" {
		req.Header.Set("Cookie", strings.SplitN(cookie, ";", 2)[0])
	}
	for k, v := range hdr {
		if k == "Host" {
			req.Host = v // net/http ignores a Host entry in Header
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestAuthRules(t *testing.T) {
	ts, _, _ := newTestServer(t)
	cookie := pair(t, ts)
	x := map[string]string{"X-Zunoteit": "1"}

	check := func(name string, resp *http.Response, want int) {
		t.Helper()
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("%s: got %d want %d", name, resp.StatusCode, want)
		}
	}
	check("page without token", do(t, ts, "", "GET", "/", "", nil), 401)
	check("page wrong token", do(t, ts, "", "GET", "/?t=nope", "", nil), 401)
	check("state without cookie", do(t, ts, "", "GET", "/api/state", "", nil), 401)
	check("state token in query only", do(t, ts, "", "GET", "/api/state?t="+testToken, "", nil), 401)
	check("state with cookie", do(t, ts, cookie, "GET", "/api/state", "", nil), 200)
	check("write without custom header", do(t, ts, cookie, "PUT", "/api/note", `{"text":"x"}`, nil), 403)
	check("write from foreign origin", do(t, ts, cookie, "PUT", "/api/note", `{"text":"x"}`, map[string]string{"X-Zunoteit": "1", "Origin": "http://evil.example"}), 403)
	check("write ok", do(t, ts, cookie, "PUT", "/api/note", `{"text":"x","client":"c"}`, x), 200)
	check("rebinding host rejected", do(t, ts, cookie, "GET", "/api/state", "", map[string]string{"Host": "evil.example"}), 403)
	check("static assets are public", do(t, ts, "", "GET", "/app.js", "", nil), 200)
	check("download needs auth", do(t, ts, "", "GET", "/f/anything", "", nil), 401)
}

func TestUploadDownloadDelete(t *testing.T) {
	ts, _, _ := newTestServer(t)
	cookie := pair(t, ts)
	x := map[string]string{"X-Zunoteit": "1"}

	r := do(t, ts, cookie, "PUT", "/api/files?name=..%2F..%2Fa%20b.txt", "payload", x)
	r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatalf("upload: %d", r.StatusCode)
	}
	r = do(t, ts, cookie, "GET", "/f/a%20b.txt", "", nil)
	b, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if r.StatusCode != 200 || string(b) != "payload" {
		t.Fatalf("download: %d %q", r.StatusCode, b)
	}
	if cd := r.Header.Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment") {
		t.Fatalf("must be an attachment, got %q", cd)
	}
	// HTML must never be rendered inline from this origin.
	do(t, ts, cookie, "PUT", "/api/files?name=x.html", "<script>alert(1)</script>", x).Body.Close()
	r = do(t, ts, cookie, "GET", "/f/x.html?inline=1", "", nil)
	r.Body.Close()
	if !strings.HasPrefix(r.Header.Get("Content-Disposition"), "attachment") || r.Header.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("html served inline: %v", r.Header)
	}
	r = do(t, ts, cookie, "GET", "/f/..%2Fnote.json", "", nil)
	r.Body.Close()
	if r.StatusCode != 404 {
		t.Fatalf("traversal download: %d", r.StatusCode)
	}
	r = do(t, ts, cookie, "DELETE", "/api/files?name=a%20b.txt", "", x)
	r.Body.Close()
	r = do(t, ts, cookie, "GET", "/f/a%20b.txt", "", nil)
	r.Body.Close()
	if r.StatusCode != 404 {
		t.Fatalf("deleted file still served: %d", r.StatusCode)
	}
}

func TestEventsDeliverNoteAndFiles(t *testing.T) {
	ts, _, _ := newTestServer(t)
	cookie := pair(t, ts)
	x := map[string]string{"X-Zunoteit": "1"}

	req, _ := http.NewRequest("GET", ts.URL+"/api/events?id=dev1&label=Test", nil)
	req.Header.Set("Cookie", strings.SplitN(cookie, ";", 2)[0])
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lines := make(chan string, 64)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()
	wait := func(sub string) string {
		t.Helper()
		deadline := time.After(3 * time.Second)
		for {
			select {
			case l := <-lines:
				if strings.Contains(l, sub) {
					return l
				}
			case <-deadline:
				t.Fatalf("timed out waiting for %q", sub)
			}
		}
	}
	wait("event: clients")
	do(t, ts, cookie, "PUT", "/api/note", `{"text":"hello","client":"other","label":"iPhone"}`, x).Body.Close()
	if l := wait(`"text":"hello"`); !strings.Contains(l, `"by":"iPhone"`) {
		t.Fatalf("note event lacks author: %s", l)
	}
	do(t, ts, cookie, "PUT", "/api/files?name=new.txt", "z", x).Body.Close()
	wait(`"name":"new.txt"`)
}

func TestHostAllowed(t *testing.T) {
	for h, want := range map[string]bool{
		"192.168.1.5:8787": true, "localhost:8787": true, "[::1]:8787": true, "desktop-abc:8787": true,
		"mypc.local": true, "evil.example": false, "evil.example:8787": false, "1.2.3.4.evil.com": false,
	} {
		if got := hostAllowed(h); got != want {
			t.Errorf("hostAllowed(%q)=%v want %v", h, got, want)
		}
	}
}
