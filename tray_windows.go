//go:build windows

package main

import (
	_ "embed"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// The Windows tray: a hidden window that owns a notification-area icon and a
// menu, written against the plain Win32 API with the standard library only.
// The page itself is shown in an app-style window (no tabs, no address bar).

const trayAvailable = true

//go:embed assets/zunoteit.ico
var trayICO []byte

// System DLLs are loaded by full path, so a look-alike DLL placed next to the
// program can never be picked up.
func sysDLL(name string) *syscall.LazyDLL {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	return syscall.NewLazyDLL(filepath.Join(root, "System32", name))
}

var (
	user32   = sysDLL("user32.dll")
	kernel32 = sysDLL("kernel32.dll")
	shell32  = sysDLL("shell32.dll")
	advapi32 = sysDLL("advapi32.dll")
	ole32    = sysDLL("ole32.dll")

	pRegisterClassExW         = user32.NewProc("RegisterClassExW")
	pCreateWindowExW          = user32.NewProc("CreateWindowExW")
	pDefWindowProcW           = user32.NewProc("DefWindowProcW")
	pDestroyWindow            = user32.NewProc("DestroyWindow")
	pGetMessageW              = user32.NewProc("GetMessageW")
	pTranslateMessage         = user32.NewProc("TranslateMessage")
	pDispatchMessageW         = user32.NewProc("DispatchMessageW")
	pPostMessageW             = user32.NewProc("PostMessageW")
	pPostQuitMessage          = user32.NewProc("PostQuitMessage")
	pFindWindowW              = user32.NewProc("FindWindowW")
	pCreatePopupMenu          = user32.NewProc("CreatePopupMenu")
	pAppendMenuW              = user32.NewProc("AppendMenuW")
	pDestroyMenu              = user32.NewProc("DestroyMenu")
	pTrackPopupMenu           = user32.NewProc("TrackPopupMenu")
	pSetMenuDefaultItem       = user32.NewProc("SetMenuDefaultItem")
	pGetCursorPos             = user32.NewProc("GetCursorPos")
	pSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	pRegisterWindowMessageW   = user32.NewProc("RegisterWindowMessageW")
	pGetSystemMetrics         = user32.NewProc("GetSystemMetrics")
	pCreateIconFromResourceEx = user32.NewProc("CreateIconFromResourceEx")
	pLoadIconW                = user32.NewProc("LoadIconW")
	pDestroyIcon              = user32.NewProc("DestroyIcon")
	pMessageBoxW              = user32.NewProc("MessageBoxW")
	pShowWindow               = user32.NewProc("ShowWindow")
	pIsIconic                 = user32.NewProc("IsIconic")
	pSetTimer                 = user32.NewProc("SetTimer")
	pKillTimer                = user32.NewProc("KillTimer")

	pShellNotifyIconW     = shell32.NewProc("Shell_NotifyIconW")
	pSHBrowseForFolderW   = shell32.NewProc("SHBrowseForFolderW")
	pSHGetPathFromIDListW = shell32.NewProc("SHGetPathFromIDListW")

	pCoInitializeEx = ole32.NewProc("CoInitializeEx")
	pCoTaskMemFree  = ole32.NewProc("CoTaskMemFree")

	pGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
	pCreateMutexW             = kernel32.NewProc("CreateMutexW")
	pAttachConsole            = kernel32.NewProc("AttachConsole")
	pFreeConsole              = kernel32.NewProc("FreeConsole")
	pGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")

	pRegSetValueExW = advapi32.NewProc("RegSetValueExW")
	pRegDeleteValue = advapi32.NewProc("RegDeleteValueW")
)

const (
	trayClass = "zuNoteITTrayWindow"
	mutexName = `Local\zuNoteIT.tray`
	runKeyW   = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue  = "zuNoteIT"

	wmNull      = 0x0000
	wmDestroy   = 0x0002
	wmClose     = 0x0010
	wmQueryEnd  = 0x0011
	wmEndSess   = 0x0016
	wmTimer     = 0x0113
	wmUser      = 0x0400
	wmApp       = 0x8000
	wmTray      = wmApp + 1
	wmAppShow   = wmApp + 2
	wmAppUpload = wmApp + 3

	wmLButtonUp         = 0x0202
	wmRButtonUp         = 0x0205
	ninBalloonUserClick = wmUser + 5

	nimAdd    = 0
	nimModify = 1
	nimDelete = 2

	nifMessage = 0x1
	nifIcon    = 0x2
	nifTip     = 0x4
	nifInfo    = 0x10
	niifInfo   = 0x1

	mfString    = 0x0
	mfGrayed    = 0x1
	mfChecked   = 0x8
	mfSeparator = 0x800

	tpmRightButton = 0x2
	tpmReturnCmd   = 0x100

	smCxSmIcon = 49

	bifReturnOnlyFSDirs = 0x1
	bifNewDialogStyle   = 0x40

	mbIconError = 0x10

	errorAlreadyExists = 183
	hkeyCurrentUser    = 0x80000001
	regSZ              = 1

	idOpen      = 1
	idQR        = 2
	idFolder    = 3
	idChooseDir = 4
	idAutostart = 5
	idAbout     = 6
	idExit      = 9
)

// ---- text ----

type trayText struct {
	open, qr, folder, chooseDir, chooseTitle, autostart, exit string
	gotFile, gotFiles, errTitle                               string
}

func pickText() trayText {
	lang, _, _ := pGetUserDefaultUILanguage.Call()
	switch lang & 0x3ff {
	case 0x19: // Russian
		return trayText{"Открыть zuNoteIT", "Показать QR для телефона", "Папка с файлами", "Сменить папку для файлов…",
			"Выберите папку для принятых файлов (уже принятые останутся в старой папке)", "Запускать вместе с Windows", "Выйти",
			"Получен файл: %s", "Получено файлов: %d", "zuNoteIT"}
	case 0x22: // Ukrainian
		return trayText{"Відкрити zuNoteIT", "Показати QR для телефона", "Тека з файлами", "Змінити теку для файлів…",
			"Виберіть теку для отриманих файлів (уже отримані залишаться в старій теці)", "Запускати разом із Windows", "Вийти",
			"Отримано файл: %s", "Отримано файлів: %d", "zuNoteIT"}
	}
	return trayText{"Open zuNoteIT", "Show QR code for the phone", "Files folder", "Change files folder…",
		"Choose a folder for received files (files already received stay in the old folder)", "Start with Windows", "Exit",
		"File received: %s", "Files received: %d", "zuNoteIT"}
}

// ---- small helpers ----

func utf16p(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil { // a NUL inside the text: cut it there
		for i := 0; i < len(s); i++ {
			if s[i] == 0 {
				p, _ = syscall.UTF16PtrFromString(s[:i])
				break
			}
		}
	}
	return p
}

func copyUTF16(dst []uint16, s string) {
	u, err := syscall.UTF16FromString(s)
	if err != nil {
		return
	}
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// ---- log (there is no console in tray mode) ----

func trayStartLog(cdir string) {
	path := filepath.Join(cdir, "zunoteit.log")
	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if st, err := os.Stat(path); err == nil && st.Size() > 256<<10 {
		flags = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	}
	f, err := os.OpenFile(path, flags, 0o600)
	if err != nil {
		return
	}
	os.Stderr = f
	log.SetOutput(f)
	log.SetFlags(log.LstdFlags)
	log.Printf("zuNoteIT %s started", version)
}

func trayLogf(format string, args ...any) { log.Printf(format, args...) }

func showError(msg string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16p(msg))), uintptr(unsafe.Pointer(utf16p("zuNoteIT"))), mbIconError)
}

// platformInit lets `zunoteit.exe --version` and `--help` print into the
// terminal they were started from, although the program has no console of its own.
func platformInit() {
	if len(os.Args) < 2 {
		return
	}
	if r, _, _ := pAttachConsole.Call(uintptr(^uint32(0))); r == 0 {
		return
	}
	if h, _ := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE); h == 0 || h == syscall.InvalidHandle {
		if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stdout = f
		}
	}
	if h, _ := syscall.GetStdHandle(syscall.STD_ERROR_HANDLE); h == 0 || h == syscall.InvalidHandle {
		if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stderr = f
		}
	}
}

// ---- one copy at a time ----

func findTrayWindow() uintptr {
	h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(utf16p(trayClass))), 0)
	return h
}

// trayAlreadyRunning reports whether another copy owns the tray. If so, that
// copy is asked to show its window, so a second double-click does something useful.
func trayAlreadyRunning() bool {
	h, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(utf16p(mutexName))))
	if h == 0 {
		return false
	}
	if errors.Is(err, syscall.Errno(errorAlreadyExists)) {
		if w := findTrayWindow(); w != 0 {
			pPostMessageW.Call(w, wmAppShow, 0, 0)
		}
		return true
	}
	return false // keep the mutex handle open for the life of the process
}

func trayQuit() {
	if w := findTrayWindow(); w != 0 {
		pPostMessageW.Call(w, wmClose, 0, 0)
	}
}

// ---- uploads from other devices -> a notification ----

var uploads struct {
	sync.Mutex
	hwnd  uintptr
	names []string
}

func trayNotifyUpload(name string) {
	uploads.Lock()
	h := uploads.hwnd
	if h != 0 && len(uploads.names) < 50 {
		uploads.names = append(uploads.names, name)
	}
	uploads.Unlock()
	if h != 0 {
		pPostMessageW.Call(h, wmAppUpload, 0, 0)
	}
}

// ---- the tray ----

type trayState struct {
	app        *appCtx
	hwnd       uintptr
	icon       uintptr
	msgTaskbar uint32
	nid        notifyIconData
	added      bool
	text       trayText
	exe        string
}

var tr *trayState

func runTray(app *appCtx) (err error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer func() {
		if r := recover(); r != nil {
			trayLogf("tray panic: %v", r)
			err = fmt.Errorf("tray crashed: %v", r)
		}
	}()

	// If we were started from a terminal, let go of it: closing that terminal
	// must not take the tray program down with it.
	pFreeConsole.Call()
	pCoInitializeEx.Call(0, 2) // apartment threaded, needed by the folder picker
	t := &trayState{app: app, text: pickText()}
	t.exe, _ = os.Executable()
	tr = t

	inst, _, _ := pGetModuleHandleW.Call(0)
	cls := utf16p(trayClass)
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  inst,
		ClassName: cls,
	}
	if r, _, e := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %v", e)
	}
	// A normal (never shown) window rather than a message-only one: only normal
	// windows get the "TaskbarCreated" broadcast after Explorer restarts.
	hwnd, _, e := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(utf16p("zuNoteIT"))),
		0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %v", e)
	}
	t.hwnd = hwnd
	m, _, _ := pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(utf16p("TaskbarCreated"))))
	t.msgTaskbar = uint32(m)

	size, _, _ := pGetSystemMetrics.Call(smCxSmIcon)
	if size == 0 {
		size = 16
	}
	t.icon = makeIcon(int(size))
	if !t.addIcon() {
		// Right after sign-in the taskbar may not exist yet. Keep trying; Windows
		// also sends "TaskbarCreated" once it is there.
		trayLogf("tray icon not added yet, will retry")
		pSetTimer.Call(hwnd, 1, 3000, 0)
	}
	uploads.Lock()
	uploads.hwnd = hwnd
	uploads.Unlock()

	if !app.noBrowser {
		t.openWindow("")
	}

	var m2 msgT
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m2)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m2)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m2)))
	}
	uploads.Lock()
	uploads.hwnd = 0
	uploads.Unlock()
	return nil
}

func wndProc(hwnd, msg, wp, lp uintptr) uintptr {
	t := tr
	if t != nil {
		if t.msgTaskbar != 0 && uint32(msg) == t.msgTaskbar {
			t.addIcon() // Explorer restarted: put the icon back
			return 0
		}
		switch uint32(msg) {
		case wmTray:
			switch uint32(lp) {
			case wmLButtonUp:
				t.openWindow("")
			case wmRButtonUp:
				t.showMenu()
			case ninBalloonUserClick:
				t.openFolder()
			}
			return 0
		case wmTimer:
			if t.addIcon() {
				pKillTimer.Call(hwnd, 1)
			}
			return 0
		case wmAppShow:
			t.openWindow("")
			return 0
		case wmAppUpload:
			t.notifyUploads()
			return 0
		case wmQueryEnd:
			return 1
		case wmEndSess:
			if wp != 0 {
				t.removeIcon()
			}
			return 0
		case wmClose:
			t.removeIcon()
			pDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			pPostQuitMessage.Call(0)
			return 0
		}
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

// ---- icon ----

func makeIcon(size int) uintptr {
	if frames, err := parseICO(trayICO); err == nil {
		if f, ok := pickFrame(frames, size); ok {
			h, _, _ := pCreateIconFromResourceEx.Call(uintptr(unsafe.Pointer(&f.data[0])), uintptr(len(f.data)),
				1, 0x00030000, uintptr(f.w), uintptr(f.h), 0)
			if h != 0 {
				return h
			}
		}
	}
	h, _, _ := pLoadIconW.Call(0, 32512) // IDI_APPLICATION, so the tray still works
	return h
}

func (t *trayState) addIcon() bool {
	t.nid = notifyIconData{
		Size:            uint32(unsafe.Sizeof(notifyIconData{})),
		Hwnd:            t.hwnd,
		ID:              1,
		Flags:           nifMessage | nifIcon | nifTip,
		CallbackMessage: wmTray,
		Icon:            t.icon,
	}
	copyUTF16(t.nid.Tip[:], "zuNoteIT")
	r, _, _ := pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&t.nid)))
	t.added = r != 0
	return t.added
}

func (t *trayState) removeIcon() {
	pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&t.nid)))
	if t.icon != 0 {
		pDestroyIcon.Call(t.icon)
		t.icon = 0
	}
}

func (t *trayState) balloon(title, text string) {
	if !t.added {
		return
	}
	n := t.nid
	n.Flags = nifInfo
	n.InfoFlags = niifInfo
	copyUTF16(n.InfoTitle[:], title)
	copyUTF16(n.Info[:], text)
	pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&n)))
}

func (t *trayState) notifyUploads() {
	uploads.Lock()
	names := uploads.names
	uploads.names = nil
	uploads.Unlock()
	switch len(names) {
	case 0:
	case 1:
		t.balloon(t.text.errTitle, fmt.Sprintf(t.text.gotFile, names[0]))
	default:
		t.balloon(t.text.errTitle, fmt.Sprintf(t.text.gotFiles, len(names)))
	}
}

// ---- menu ----

func (t *trayState) showMenu() {
	h, _, _ := pCreatePopupMenu.Call()
	if h == 0 {
		return
	}
	defer pDestroyMenu.Call(h)
	add := func(flags, id uintptr, text string) {
		pAppendMenuW.Call(h, flags, id, uintptr(unsafe.Pointer(utf16p(text))))
	}
	sep := func() { pAppendMenuW.Call(h, mfSeparator, 0, 0) }

	add(mfString, idOpen, t.text.open)
	add(mfString, idQR, t.text.qr)
	sep()
	add(mfString, idFolder, t.text.folder)
	add(mfString, idChooseDir, t.text.chooseDir)
	flags := uintptr(mfString)
	if autostartEnabled() {
		flags |= mfChecked
	}
	add(flags, idAutostart, t.text.autostart)
	sep()
	add(mfGrayed, idAbout, "zuNoteIT "+version)
	add(mfString, idExit, t.text.exit)
	pSetMenuDefaultItem.Call(h, idOpen, 0)

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(t.hwnd) // otherwise the menu does not close when you click elsewhere
	cmd, _, _ := pTrackPopupMenu.Call(h, tpmRightButton|tpmReturnCmd, uintptr(pt.X), uintptr(pt.Y), 0, t.hwnd, 0)
	pPostMessageW.Call(t.hwnd, wmNull, 0, 0)

	switch cmd {
	case idOpen:
		t.openWindow("")
	case idQR:
		t.openWindow("#qr")
	case idFolder:
		t.openFolder()
	case idChooseDir:
		t.chooseDir()
	case idAutostart:
		if err := setAutostart(!autostartEnabled(), t.exe); err != nil {
			trayLogf("autostart: %v", err)
			showError(err.Error())
		}
	case idExit:
		pPostMessageW.Call(t.hwnd, wmClose, 0, 0)
	}
}

// ---- actions ----

// openWindow shows the page in an app-style window: Edge (always present on
// Windows 10 and 11) or Chrome with --app, which has no tabs or address bar.
// If neither is found, the default browser is used.
func (t *trayState) openWindow(fragment string) {
	if fragment == "" && focusAppWindow() {
		return
	}
	url := t.app.windowURL(fragment)
	for _, b := range appBrowsers() {
		if !fileExists(b) {
			continue
		}
		cmd := exec.Command(b,
			"--app="+url,
			"--user-data-dir="+filepath.Join(t.app.cdir, "window"),
			"--no-first-run", "--no-default-browser-check",
			"--window-size=1000,720")
		if err := cmd.Start(); err != nil {
			trayLogf("start %s: %v", b, err)
			continue
		}
		go func() { _ = cmd.Wait() }()
		return
	}
	openBrowser(url)
}

// focusAppWindow brings an already open zuNoteIT window to the front, so that
// clicking the tray icon twice does not pile up windows. App windows of Edge
// and Chrome are top-level windows of class Chrome_WidgetWin_1 titled like the page.
func focusAppWindow() bool {
	h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(utf16p("Chrome_WidgetWin_1"))), uintptr(unsafe.Pointer(utf16p("zuNoteIT"))))
	if h == 0 {
		return false
	}
	if r, _, _ := pIsIconic.Call(h); r != 0 {
		pShowWindow.Call(h, 9) // SW_RESTORE
	}
	pSetForegroundWindow.Call(h)
	return true
}

func appBrowsers() []string {
	var out []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if d := os.Getenv(env); d != "" {
			out = append(out, filepath.Join(d, "Microsoft", "Edge", "Application", "msedge.exe"))
		}
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
		if d := os.Getenv(env); d != "" {
			out = append(out, filepath.Join(d, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	return out
}

func (t *trayState) openFolder() {
	cmd := exec.Command("explorer.exe", t.app.store.Dir())
	if cmd.Start() == nil {
		go func() { _ = cmd.Wait() }()
	}
}

func (t *trayState) chooseDir() {
	pSetForegroundWindow.Call(t.hwnd)
	path := pickFolder(t.hwnd, t.text.chooseTitle)
	if path == "" {
		return
	}
	if err := t.app.setFilesDir(path); err != nil {
		trayLogf("change folder: %v", err)
		showError(err.Error())
	}
}

func pickFolder(owner uintptr, title string) string {
	display := make([]uint16, 260)
	bi := browseInfo{Owner: owner, DisplayName: &display[0], Title: utf16p(title), Flags: bifReturnOnlyFSDirs | bifNewDialogStyle}
	pidl, _, _ := pSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(pidl)
	buf := make([]uint16, 1024)
	if r, _, _ := pSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&buf[0]))); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

// ---- start with Windows ----

func autostartEnabled() bool {
	var k syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, utf16p(runKeyW), 0, syscall.KEY_QUERY_VALUE, &k) != nil {
		return false
	}
	defer syscall.RegCloseKey(k)
	var typ, n uint32
	return syscall.RegQueryValueEx(k, utf16p(runValue), nil, &typ, nil, &n) == nil
}

func setAutostart(on bool, exe string) error {
	var k syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, utf16p(runKeyW), 0, syscall.KEY_SET_VALUE, &k); err != nil {
		return err
	}
	defer syscall.RegCloseKey(k)
	if !on {
		r, _, _ := pRegDeleteValue.Call(uintptr(k), uintptr(unsafe.Pointer(utf16p(runValue))))
		if r != 0 && r != 2 { // 2 = the value was not there
			return syscall.Errno(r)
		}
		return nil
	}
	val, err := syscall.UTF16FromString(`"` + exe + `" --no-browser`)
	if err != nil {
		return err
	}
	r, _, _ := pRegSetValueExW.Call(uintptr(k), uintptr(unsafe.Pointer(utf16p(runValue))), 0, regSZ,
		uintptr(unsafe.Pointer(&val[0])), uintptr(len(val)*2))
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}
