//go:build !windows

package main

import (
	"fmt"
	"os"
)

// The tray icon is Windows-only; on macOS and Linux zuNoteIT runs in the terminal.

const trayAvailable = false

func platformInit()                       {}
func runTray(*appCtx) error               { return nil }
func trayAlreadyRunning() bool            { return false }
func trayStartLog(string)                 {}
func trayNotifyUpload(string)             {}
func showError(msg string)                { fmt.Fprintln(os.Stderr, msg) }
func trayLogf(format string, args ...any) { fmt.Fprintf(os.Stderr, format+"\n", args...) }

func trayQuit() {
	fmt.Fprintln(os.Stderr, "--quit only applies to the Windows tray version")
}
