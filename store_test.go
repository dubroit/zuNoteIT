package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeName(t *testing.T) {
	cases := map[string]string{
		"photo.jpg":             "photo.jpg",
		"../../evil.txt":        "evil.txt",
		`C:\Windows\system.ini`: "system.ini",
		"a/b/c.txt":             "c.txt",
		"con.txt":               "_con.txt",
		"NUL":                   "_NUL",
		"report: final?.pdf":    "report_ final_.pdf",
		"  .hidden":             "hidden",
		"trailing dots...":      "trailing dots",
		"":                      "file",
		"\x00\x01":              "file",
		"Отчёт №1 (финал).txt":  "Отчёт №1 (финал).txt",
		"tab\tname.txt":         "tabname.txt",
	}
	for in, want := range cases {
		if got := sanitizeName(in); got != want {
			t.Errorf("sanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
	long := strings.Repeat("я", 300) + ".mp4"
	got := sanitizeName(long)
	if len(got) > 200 || !strings.HasSuffix(got, ".mp4") {
		t.Errorf("long name not shortened safely: %d bytes, %q", len(got), got[len(got)-8:])
	}
}

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	st, err := NewStore(filepath.Join(dir, "files"), filepath.Join(dir, "note.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestSaveIsByteExactAndDeduplicates(t *testing.T) {
	st := newTestStore(t)
	payload := bytes.Repeat([]byte{0, 1, 2, 3, 255, 254}, 100000)
	a, err := st.Save("pic.jpg", bytes.NewReader(payload), 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := st.Save("pic.jpg", bytes.NewReader(payload), 0)
	if err != nil {
		t.Fatal(err)
	}
	if a.Name != "pic.jpg" || b.Name != "pic (1).jpg" {
		t.Fatalf("names: %q %q", a.Name, b.Name)
	}
	got, _ := os.ReadFile(filepath.Join(st.Dir(), "pic (1).jpg"))
	if !bytes.Equal(got, payload) {
		t.Fatal("stored bytes differ from uploaded bytes")
	}
	files, _ := st.ListFiles()
	if len(files) != 2 {
		t.Fatalf("want 2 files, got %d", len(files))
	}
	// No leftovers from the temp area.
	left, _ := os.ReadDir(st.tmpDir)
	if len(left) != 0 {
		t.Fatalf("temp files left behind: %d", len(left))
	}
}

func TestSaveRespectsLimit(t *testing.T) {
	st := newTestStore(t)
	_, err := st.Save("big.bin", bytes.NewReader(make([]byte, 2048)), 1024)
	if err != ErrTooLarge {
		t.Fatalf("want ErrTooLarge, got %v", err)
	}
	if files, _ := st.ListFiles(); len(files) != 0 {
		t.Fatal("oversized upload must not leave a file")
	}
	if left, _ := os.ReadDir(st.tmpDir); len(left) != 0 {
		t.Fatal("oversized upload must not leave a temp file")
	}
}

func TestLookupGuards(t *testing.T) {
	st := newTestStore(t)
	if _, err := st.Save("ok.txt", strings.NewReader("x"), 0); err != nil {
		t.Fatal(err)
	}
	// A secret outside the folder that traversal would reach.
	secret := filepath.Join(filepath.Dir(st.Dir()), "secret.txt")
	_ = os.WriteFile(secret, []byte("s"), 0o600)
	for _, bad := range []string{"../secret.txt", "..", ".", "", ".zunoteit-tmp", "a/b", `a\b`, "x:y", "\x00"} {
		if f, _, err := st.Open(bad); err == nil {
			f.Close()
			t.Errorf("Open(%q) should fail", bad)
		}
		if err := st.Delete(bad); err == nil {
			t.Errorf("Delete(%q) should fail", bad)
		}
	}
	if _, err := os.Stat(secret); err != nil {
		t.Fatal("secret outside the folder was touched")
	}
	if f, _, err := st.Open("ok.txt"); err != nil {
		t.Fatal(err)
	} else {
		f.Close()
	}
}

func TestNotePersistsUnlessEphemeral(t *testing.T) {
	dir := t.TempDir()
	np := filepath.Join(dir, "note.json")
	st, _ := NewStore(filepath.Join(dir, "f"), np, false)
	n1 := st.SetNote("secret", "iPhone", "c1")
	st2, _ := NewStore(filepath.Join(dir, "f"), np, false)
	if got := st2.Note(); got.Text != "secret" || got.Rev != n1.Rev || got.From != "" {
		t.Fatalf("note not restored properly: %+v", got)
	}
	dir2 := t.TempDir()
	np2 := filepath.Join(dir2, "note.json")
	eph, _ := NewStore(filepath.Join(dir2, "f"), np2, true)
	eph.SetNote("never on disk", "PC", "c1")
	if _, err := os.Stat(np2); err == nil {
		t.Fatal("ephemeral mode wrote the note to disk")
	}
}

func TestContentDisposition(t *testing.T) {
	got := contentDisposition("attachment", `Отчёт "v2" 100%.txt`)
	if !strings.Contains(got, `filename="`) || strings.ContainsAny(strings.SplitN(got, `filename*`, 2)[0][len(`attachment; filename="`):len(strings.SplitN(got, `filename*`, 2)[0])-3], `"%`) {
		t.Errorf("ascii fallback not clean: %s", got)
	}
	if !strings.Contains(got, "filename*=UTF-8''%D0%9E%D1%82%D1%87%D1%91%D1%82%20%22v2%22%20100%25.txt") {
		t.Errorf("rfc5987 part wrong: %s", got)
	}
}

func TestSetDirSwitchesFolder(t *testing.T) {
	a, b := t.TempDir(), filepath.Join(t.TempDir(), "other")
	st, err := NewStore(a, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Save("one.txt", strings.NewReader("1"), 0); err != nil {
		t.Fatal(err)
	}
	if err := st.SetDir(b); err != nil {
		t.Fatal(err)
	}
	if st.Dir() != b {
		t.Fatalf("Dir() = %q, want %q", st.Dir(), b)
	}
	if files, _ := st.ListFiles(); len(files) != 0 {
		t.Fatalf("new folder should be empty, got %v", files)
	}
	if _, err := st.Save("two.txt", strings.NewReader("2"), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(b, "two.txt")); err != nil {
		t.Fatalf("file did not land in the new folder: %v", err)
	}
	if _, err := os.Stat(filepath.Join(a, "one.txt")); err != nil {
		t.Fatalf("old file must stay in the old folder: %v", err)
	}
}
