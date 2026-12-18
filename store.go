package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Note is the shared text that every connected device edits.
type Note struct {
	Text string `json:"text"`
	Rev  int64  `json:"rev"`
	By   string `json:"by"`   // label of the device that made the last edit
	From string `json:"from"` // client id of that device (not persisted)
	At   int64  `json:"at"`   // unix milliseconds
}

// FileInfo describes one file in the tray folder.
type FileInfo struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	MTime   int64  `json:"mtime"` // unix milliseconds
	Kind    string `json:"kind"`  // image, video, audio, other
	Preview bool   `json:"preview"`
}

var (
	ErrTooLarge = errors.New("file is too large")
	ErrBadName  = errors.New("invalid file name")
)

type Store struct {
	mu        sync.Mutex
	dmu       sync.RWMutex // guards dir and tmpDir, which SetDir can change
	dir       string
	tmpDir    string
	notePath  string
	ephemeral bool
	note      Note
}

func NewStore(dir, notePath string, ephemeral bool) (*Store, error) {
	st := &Store{dir: dir, tmpDir: filepath.Join(dir, ".zunoteit-tmp"), notePath: notePath, ephemeral: ephemeral}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	// Leftovers from interrupted uploads.
	_ = os.RemoveAll(st.tmpDir)
	if err := os.MkdirAll(st.tmpDir, 0o755); err != nil {
		return nil, err
	}
	if !ephemeral && notePath != "" {
		if b, err := os.ReadFile(notePath); err == nil {
			_ = json.Unmarshal(b, &st.note)
			st.note.From = ""
		}
	}
	return st, nil
}

func (st *Store) Dir() string {
	st.dmu.RLock()
	defer st.dmu.RUnlock()
	return st.dir
}

func (st *Store) dirs() (dir, tmp string) {
	st.dmu.RLock()
	defer st.dmu.RUnlock()
	return st.dir, st.tmpDir
}

// SetDir switches the tray folder. Files already in the old folder stay there.
func (st *Store) SetDir(dir string) error {
	tmp := filepath.Join(dir, ".zunoteit-tmp")
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return err
	}
	st.dmu.Lock()
	st.dir, st.tmpDir = dir, tmp
	st.dmu.Unlock()
	return nil
}

func (st *Store) Note() Note {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.note
}

func (st *Store) SetNote(text, by, from string) Note {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.note = Note{Text: text, Rev: st.note.Rev + 1, By: by, From: from, At: time.Now().UnixMilli()}
	if !st.ephemeral && st.notePath != "" {
		persist := st.note
		persist.From = ""
		if b, err := json.Marshal(persist); err == nil {
			tmp := st.notePath + ".tmp"
			if os.WriteFile(tmp, b, 0o600) == nil {
				_ = os.Rename(tmp, st.notePath)
			}
		}
	}
	return st.note
}

// ---- files ----

var safeInline = map[string]string{
	".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".gif": "image/gif",
	".webp": "image/webp", ".avif": "image/avif", ".bmp": "image/bmp",
	".mp4": "video/mp4", ".m4v": "video/mp4", ".mov": "video/quicktime", ".webm": "video/webm",
	".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".wav": "audio/wav", ".ogg": "audio/ogg",
}

var imageExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
	".avif": true, ".bmp": true, ".heic": true, ".heif": true, ".svg": true}

func fileKind(name string) (kind string, preview bool) {
	ext := strings.ToLower(filepath.Ext(name))
	switch {
	case imageExt[ext]:
		_, ok := safeInline[ext]
		return "image", ok
	case strings.HasPrefix(safeInline[ext], "video/"), ext == ".avi", ext == ".mkv":
		return "video", false
	case strings.HasPrefix(safeInline[ext], "audio/"), ext == ".flac":
		return "audio", false
	}
	return "other", false
}

var winReserved = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true}

// sanitizeName turns whatever the browser sent into a name that is safe to
// create on Windows, macOS and Linux.
func sanitizeName(raw string) string {
	if !utf8.ValidString(raw) {
		raw = strings.ToValidUTF8(raw, "_")
	}
	// Keep only the last path element, whichever separator was used.
	if i := strings.LastIndexAny(raw, `/\`); i >= 0 {
		raw = raw[i+1:]
	}
	var sb strings.Builder
	for _, r := range raw {
		switch {
		case r < 32 || r == 127:
			// drop control characters
		case strings.ContainsRune(`<>:"|?*`, r):
			sb.WriteRune('_')
		default:
			sb.WriteRune(r)
		}
	}
	name := strings.TrimRight(sb.String(), " .")
	name = strings.TrimLeft(name, " .")
	if name == "" {
		name = "file"
	}
	stem := name
	if i := strings.IndexByte(name, '.'); i >= 0 {
		stem = name[:i]
	}
	if winReserved[strings.ToUpper(stem)] {
		name = "_" + name
	}
	// Keep names within common filesystem limits (255 bytes), preserving the extension.
	if len(name) > 200 {
		ext := filepath.Ext(name)
		if len(ext) > 20 {
			ext = ""
		}
		base := name[:len(name)-len(ext)]
		for len(base) > 200-len(ext) {
			_, sz := utf8.DecodeLastRuneInString(base)
			base = base[:len(base)-sz]
		}
		name = base + ext
	}
	return name
}

// validLookupName guards Open/Delete against traversal and odd names.
func validLookupName(name string) bool {
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return false
	}
	return !strings.ContainsAny(name, "/\\:\x00")
}

func (st *Store) ListFiles() ([]FileInfo, error) {
	entries, err := os.ReadDir(st.Dir())
	if err != nil {
		return []FileInfo{}, err
	}
	out := make([]FileInfo, 0, len(entries))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") || !e.Type().IsRegular() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		kind, prev := fileKind(e.Name())
		out = append(out, FileInfo{Name: e.Name(), Size: info.Size(), MTime: info.ModTime().UnixMilli(), Kind: kind, Preview: prev})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].MTime != out[j].MTime {
			return out[i].MTime > out[j].MTime
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func filesSig(files []FileInfo) string {
	var sb strings.Builder
	for _, f := range files {
		fmt.Fprintf(&sb, "%s|%d|%d\n", f.Name, f.Size, f.MTime)
	}
	return sb.String()
}

func uniqueName(dir, name string) string {
	if _, err := os.Lstat(filepath.Join(dir, name)); os.IsNotExist(err) {
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; i < 100000; i++ {
		cand := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Lstat(filepath.Join(dir, cand)); os.IsNotExist(err) {
			return cand
		}
	}
	return fmt.Sprintf("%s-%d%s", base, time.Now().UnixNano(), ext)
}

// Save streams r into the tray folder without ever re-encoding it.
func (st *Store) Save(rawName string, r io.Reader, maxBytes int64) (FileInfo, error) {
	name := sanitizeName(rawName)
	dir, tmpDir := st.dirs()
	f, err := os.CreateTemp(tmpDir, "up-*.part")
	if err != nil {
		return FileInfo{}, err
	}
	tmpName := f.Name()
	cleanup := func() { f.Close(); os.Remove(tmpName) }

	src := r
	if maxBytes > 0 {
		src = io.LimitReader(r, maxBytes+1)
	}
	n, err := io.Copy(f, src)
	if err != nil {
		cleanup()
		return FileInfo{}, err
	}
	if maxBytes > 0 && n > maxBytes {
		cleanup()
		return FileInfo{}, ErrTooLarge
	}
	if err := f.Close(); err != nil {
		os.Remove(tmpName)
		return FileInfo{}, err
	}
	_ = os.Chmod(tmpName, 0o644) // behave like an ordinary file the person created

	st.mu.Lock()
	defer st.mu.Unlock()
	final := uniqueName(dir, name)
	if err := os.Rename(tmpName, filepath.Join(dir, final)); err != nil {
		os.Remove(tmpName)
		return FileInfo{}, err
	}
	info, err := os.Stat(filepath.Join(dir, final))
	if err != nil {
		return FileInfo{}, err
	}
	kind, prev := fileKind(final)
	return FileInfo{Name: final, Size: info.Size(), MTime: info.ModTime().UnixMilli(), Kind: kind, Preview: prev}, nil
}

// Open returns a regular file from the tray folder.
func (st *Store) Open(name string) (*os.File, fs.FileInfo, error) {
	if !validLookupName(name) {
		return nil, nil, ErrBadName
	}
	p := filepath.Join(st.Dir(), name)
	li, err := os.Lstat(p)
	if err != nil {
		return nil, nil, err
	}
	if !li.Mode().IsRegular() {
		return nil, nil, ErrBadName
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, nil, err
	}
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, fi, nil
}

func (st *Store) Delete(name string) error {
	if !validLookupName(name) {
		return ErrBadName
	}
	p := filepath.Join(st.Dir(), name)
	li, err := os.Lstat(p)
	if err != nil {
		return err
	}
	if !li.Mode().IsRegular() {
		return ErrBadName
	}
	return os.Remove(p)
}

func (st *Store) DeleteAll() (int, error) {
	files, err := st.ListFiles()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, f := range files {
		if st.Delete(f.Name) == nil {
			n++
		}
	}
	return n, nil
}
