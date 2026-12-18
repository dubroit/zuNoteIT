// zuNoteIT: a shared note and file tray for your own devices, over your own
// network. No cloud, no account, nothing to install on the phone.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

var version = "0.2.0"

type Config struct {
	Token string `json:"token"`
	Port  int    `json:"port"`
	Dir   string `json:"dir"`
}

// appCtx is what the tray (Windows) needs to know about the running server.
type appCtx struct {
	srv       *Server
	store     *Store
	cfg       *Config
	cfgPath   string
	cdir      string // %AppData%\zuNoteIT and friends
	port      int
	noBrowser bool
}

// windowURL is the address of the page on this computer, with the pairing
// token so the window is signed in even after the token was renewed.
func (a *appCtx) windowURL(fragment string) string {
	return fmt.Sprintf("http://localhost:%d/?t=%s%s", a.port, a.cfg.Token, fragment)
}

// setFilesDir moves the tray to another folder and remembers the choice.
// Files already received stay in the old folder.
func (a *appCtx) setFilesDir(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	if err := a.store.SetDir(abs); err != nil {
		return err
	}
	a.cfg.Dir = abs
	if err := saveConfig(a.cfgPath, *a.cfg); err != nil {
		return err
	}
	a.srv.notifyFiles()
	return nil
}

func configDir() string {
	d, err := os.UserConfigDir()
	if err != nil || d == "" {
		d = os.TempDir()
	}
	return filepath.Join(d, "zuNoteIT")
}

func loadConfig(path string) Config {
	var c Config
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	return c
}

func saveConfig(path string, c Config) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

func newToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	if cmd.Start() == nil {
		go func() { _ = cmd.Wait() }()
	}
}

// fatal reports an error where the person will see it: in a message box when
// there is no console (tray mode), otherwise on stderr.
func fatal(tray bool, code int, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if tray {
		trayLogf("%s", msg)
		showError(msg)
	} else {
		fmt.Fprintln(os.Stderr, msg)
	}
	os.Exit(code)
}

func main() {
	platformInit()

	var (
		portFlag  = flag.Int("port", 0, "port to listen on (default: the last used port, or 8787)")
		dirFlag   = flag.String("dir", "", "folder for transferred files (default: ~/zuNoteIT)")
		noBrowser = flag.Bool("no-browser", false, "do not open the window on this computer at start")
		ephemeral = flag.Bool("ephemeral", false, "keep the shared note in memory only; never write it to disk")
		renew     = flag.Bool("new-token", false, "create a new pairing token; every paired device must scan the QR code again")
		ipFlag    = flag.String("ip", "", "address to put in the QR code and link, e.g. 192.168.1.20 (use if auto-detection picks the wrong network)")
		maxMB     = flag.Int64("max-size-mb", 0, "reject uploads larger than this many MB (0 = no limit)")
		noTray    = flag.Bool("no-tray", false, "Windows: run without the tray icon, as a plain server")
		quit      = flag.Bool("quit", false, "Windows: ask a running zuNoteIT to exit")
		showVer   = flag.Bool("version", false, "print the version and exit")
	)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "zuNoteIT %s - a shared note and file tray for your devices, on your own network.\n\nUsage: zunoteit [options]\n\n", version)
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVer {
		fmt.Println("zunoteit", version)
		return
	}
	if *quit {
		trayQuit()
		return
	}
	useTray := trayAvailable && !*noTray

	cdir := configDir()
	if err := os.MkdirAll(cdir, 0o700); err != nil {
		fatal(useTray, 1, "cannot create config folder: %v", err)
	}
	if useTray {
		if trayAlreadyRunning() {
			return // the running copy was asked to show its window
		}
		trayStartLog(cdir)
	}

	cfgPath := filepath.Join(cdir, "config.json")
	cfg := loadConfig(cfgPath)
	if cfg.Token == "" || *renew {
		cfg.Token = newToken()
	}
	if *dirFlag != "" {
		abs, err := filepath.Abs(*dirFlag)
		if err != nil {
			abs = *dirFlag
		}
		cfg.Dir = abs
	}
	if cfg.Dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		cfg.Dir = filepath.Join(home, "zuNoteIT")
	}

	want := *portFlag
	explicit := want != 0
	if want == 0 {
		want = cfg.Port
	}
	if want == 0 {
		want = 8787
	}
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", want))
	if err != nil && !explicit {
		ln, err = net.Listen("tcp", ":0")
	}
	if err != nil {
		fatal(useTray, 1, "cannot listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	cfg.Port = port
	if err := saveConfig(cfgPath, cfg); err != nil {
		fmt.Fprintln(os.Stderr, "warning: cannot save config:", err)
	}

	store, err := NewStore(cfg.Dir, filepath.Join(cdir, "note.json"), *ephemeral)
	if err != nil {
		fatal(useTray, 1, "cannot open files folder: %v", err)
	}
	srv := NewServer(cfg.Token, port, store, *maxMB<<20)
	if *ipFlag != "" {
		if net.ParseIP(*ipFlag) == nil {
			fatal(useTray, 2, "invalid --ip value: %s", *ipFlag)
		}
		srv.fixedIPs = []string{*ipFlag}
	}
	srv.onUpload = func(name string, size int64) { trayNotifyUpload(name) }
	httpSrv := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}

	stop := make(chan struct{})
	go srv.WatchFiles(stop)
	go func() {
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fatal(useTray, 1, "server error: %v", err)
		}
	}()

	app := &appCtx{srv: srv, store: store, cfg: &cfg, cfgPath: cfgPath, cdir: cdir, port: port, noBrowser: *noBrowser}
	trayDone := false
	if useTray {
		if err := runTray(app); err != nil {
			// Could not create the tray icon: keep working as a plain server.
			trayLogf("tray unavailable: %v", err)
			if !*noBrowser {
				openBrowser(app.windowURL(""))
			}
		} else {
			trayDone = true
		}
	}
	if !trayDone {
		if !useTray {
			banner(srv, cfg, port)
			if !*noBrowser {
				openBrowser(app.windowURL(""))
			}
		}
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancel()
		<-ctx.Done()
	}
	close(stop)
	sctx, scancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer scancel()
	_ = httpSrv.Shutdown(sctx)
	_ = httpSrv.Close()
	if !useTray {
		fmt.Println("\nBye.")
	}
}

func banner(srv *Server, cfg Config, port int) {
	urls := srv.lanURLs()
	fmt.Printf("\n  zuNoteIT %s\n  A shared note and file tray for your devices. Local network only.\n\n", version)
	if len(urls) == 0 {
		fmt.Printf("  No local network address found. Connect to Wi-Fi or Ethernet, then restart.\n  This computer: http://localhost:%d/?t=%s\n\n", port, cfg.Token)
	} else {
		if q, err := newQR([]byte(urls[0])); err == nil {
			fmt.Println("  Scan with your phone camera (same Wi-Fi):")
			fmt.Println()
			for _, line := range splitLines(q.terminal()) {
				fmt.Println("    " + line)
			}
		}
		fmt.Println("  Or open this link on the phone:")
		for _, u := range urls {
			fmt.Println("    " + u)
		}
		fmt.Println()
	}
	fmt.Println("  Files folder:", cfg.Dir)
	fmt.Println("  Press Ctrl+C to quit.")
	if runtime.GOOS == "windows" {
		fmt.Println("\n  If Windows asks about the firewall, allow access on private networks.")
	}
	fmt.Println()
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}
