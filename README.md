# zuNoteIT

**A shared note and a file tray for your own devices. Run it on your computer, scan a code with your phone, done.**
No app on the phone, no account, no cloud. Everything travels over your own Wi-Fi.

<p align="center"><img src="docs/hero.png" alt="zuNoteIT open on a computer and on a phone, showing the same note and file list" width="860"></p>

English · [Русский](README.ru.md)

## Why

You have a photo on your phone and need it on your computer. Or a password on your computer and need it on your phone. Today that means: open a messenger, send it to yourself, open the messenger on the other device, download it.

zuNoteIT replaces that with two things that are always the same on every device:

- **A shared note.** Type on one device, it appears on the others while you type. Tap *Copy* and paste it where you need it.
- **A file tray.** Pick files on the phone, and they land in a folder on your computer. Drop files on the computer, and the phone can download them. Files are streamed as raw bytes: no re-compression, no size limit other than your disk.

**Why I made it.** I built zuNoteIT for myself. Moving a photo or a password between my computer and my phone meant sending it to myself in a messenger, opening the messenger on the other device and downloading it again: too many steps for something that should take one. I also did not want my files to pass through someone else's server. I am sharing it in case it is useful to you too.

## How it works

```
 phone (any browser) ──── your Wi-Fi ────▶ zuNoteIT on your computer
                                            ├─ shared note   (live, over Server-Sent Events)
                                            └─ ~/zuNoteIT/     (a normal folder of files)
```

zuNoteIT is one small program. It starts a web server that is only reachable from your local network and shows a QR code. Your phone opens that address in its browser. There is nothing to install on the phone, and nothing leaves your network: the program never talks to the internet and the page loads no outside scripts, fonts or images.

## Quick start

1. Download the build for your system from the [Releases](../../releases) page and run it.
   - **Windows:** run `zuNoteIT-Setup.exe`. The installer lets you pick the folder or drive and, if you like, start zuNoteIT with Windows. Prefer no installer? `zunoteit-windows-amd64.exe` is the same program and runs from any folder. zuNoteIT sits in the notification area (the tray). See [Windows tray](#windows-tray) below. If SmartScreen warns about an unknown publisher, choose *More info → Run anyway* (the files are not code-signed, see [SmartScreen and Defender warnings](#smartscreen-and-defender-warnings)). If Windows asks about the firewall, allow **private networks**.
   - **macOS:** `chmod +x zunoteit-macos-arm64 && xattr -d com.apple.quarantine zunoteit-macos-arm64 && ./zunoteit-macos-arm64`
   - **Linux:** `chmod +x zunoteit-linux-amd64 && ./zunoteit-linux-amd64`
2. A window opens with the QR code. Join the same Wi-Fi on your phone and scan it with the camera app.
3. Optional: on the phone, use *Share → Add to Home Screen* so zuNoteIT opens like an app.

<p align="center"><img src="docs/pairing.png" alt="The pairing screen with the QR code" width="720"></p>

Next time, just start zuNoteIT again. The pairing is remembered, so your phone reconnects without scanning.

## Install from the console

On Windows you can fetch and start the installer from PowerShell. It downloads the latest release from this repository, nothing else is involved:

```powershell
iwr https://github.com/dubroit/zuNoteIT/releases/latest/download/zuNoteIT-Setup.exe -OutFile $env:TEMP\zuNoteIT-Setup.exe
& $env:TEMP\zuNoteIT-Setup.exe
```

The installer window lets you pick the folder or drive. To skip the windows and choose the folder yourself, use the standard Inno Setup options:

```powershell
& $env:TEMP\zuNoteIT-Setup.exe /VERYSILENT /SUPPRESSMSGBOXES /DIR="D:\Apps\zuNoteIT" /TASKS="autostart,desktopicon"
```

A silent install does not start the program; run `zunoteit.exe` from the chosen folder. To check a download against the release, compare `Get-FileHash $env:TEMP\zuNoteIT-Setup.exe` with `SHA256SUMS.txt` from the same release.

There is no winget, Scoop or Chocolatey package yet. If one appears, this section will say so.

## Windows tray

On Windows zuNoteIT has no console window. It lives as an icon in the notification area and keeps running when you close its window.

- **Left-click** the icon (or start zuNoteIT again) to open its window. It shows the QR code until a phone is connected. The window is Microsoft Edge (or Chrome) in app mode: no tabs, no address bar, and nothing else from your browser. Edge ships with Windows 10 and 11. If neither browser is found, the default browser is used.
- **Right-click** for the menu: open the window, show the QR code, open the files folder, **change the files folder** (for example to another drive), start with Windows, exit.
- A notification appears when a phone sends you a file. Clicking it opens the folder.
- The installer asks where to install, so the program can live on any drive. Received files go to `~/zuNoteIT` unless you change the folder from the tray menu. The installer can also add a Windows Firewall rule for private networks (when run as administrator), so the first-start prompt does not appear.
- Settings, the note and a small log (`zunoteit.log`, errors only) are in `%AppData%\zuNoteIT`.
- `zunoteit.exe --quit` asks a running copy to exit.

## SmartScreen and Defender warnings

When you start a new download, Windows may show a blue **"Windows protected your PC"** screen that says *Unknown publisher*, and Defender may occasionally flag the file. To continue, choose *More info → Run anyway*. If Defender quarantines a file, it is a false positive: you can report it at <https://www.microsoft.com/wdsi/filesubmission>. Please do not turn Defender off.

**Why it happens.** zuNoteIT is not code-signed. Windows trusts signed programs from known publishers and is cautious with new, unsigned files that few people have downloaded. That is a matter of reputation, not of what the program does.

**Why I have not "fixed" it.** Signing normally means paying for a code-signing certificate or a signing service, doing identity checks, and adding more steps to the build. There are free programs for open-source projects, but they come with their own requirements and paperwork. zuNoteIT is a free project that I made because I needed it, and I share it in case it helps someone else. For now I would rather spend my time on the program than on paying for and maintaining a signature. If the project grows, I may revisit this.

**You do not have to take my word for it.**

- All the source is in this repository. It uses only the Go standard library, so there is no third-party code to audit.
- The program never connects to the internet. It only listens on your local network.
- Release files are built from this source by [GitHub Actions](.github/workflows/release.yml), and each release has a `SHA256SUMS.txt` to check your download.
- You can build the program yourself, see [Build from source](#build-from-source).

## Things worth knowing

- **Paste a screenshot** on the computer with <kbd>Ctrl</kbd>+<kbd>V</kbd> and it is sent to the tray as a file.
- **The tray is a real folder** (`~/zuNoteIT` by default). Files you drop into it by hand show up on the phone within a couple of seconds, and files sent from the phone are already there, no download step. The *Open folder* button jumps to it.
- **The note remembers who edited last** and shows it: a blue edge means you wrote it on this device, a pink edge means another device did.
- **Interface languages:** English, Russian and Ukrainian. The browser language is used by default; the language menu in the page header overrides it and is remembered on that device. The Windows tray menu follows the Windows language.
- **Monospace toggle** in the note, handy for passwords where `0`/`O` and `l`/`1` must be told apart.

## Options

| Option | What it does |
| --- | --- |
| `--dir PATH` | Folder for transferred files (default `~/zuNoteIT`). Remembered for next time. |
| `--port N` | Port to listen on (default: the last used one, or 8787). |
| `--ip ADDRESS` | Address to put in the QR code, if auto-detection picks the wrong network (VPN, virtual adapters). |
| `--ephemeral` | Keep the note in memory only. It is never written to disk. |
| `--new-token` | Create a new pairing token. Every paired device has to scan the QR code again. |
| `--max-size-mb N` | Reject uploads larger than N megabytes. |
| `--no-browser` | Do not open the window on the computer at start. |
| `--no-tray` | Windows only: run as a plain server, without the tray icon. |
| `--quit` | Windows only: ask the running copy to exit. |

Settings and the note live in `%AppData%\zuNoteIT` (Windows), `~/Library/Application Support/zuNoteIT` (macOS) or `~/.config/zuNoteIT` (Linux).

## Security model

zuNoteIT is built for a network you trust, like your home or office Wi-Fi.

- **Pairing token.** The QR code carries a random 128-bit token. Without it the server answers `401` to everything. `--new-token` revokes all paired devices.
- **No encryption.** The connection is plain HTTP. Anyone who can capture traffic on your network could read it, so do not use zuNoteIT on open or shared public Wi-Fi.
- **Local network only.** Requests whose `Host` header is not an address on your network are rejected, which blocks DNS-rebinding attacks from web pages.
- **No cross-site writes.** Changes need a custom header and a same-origin check, so another website cannot post into your tray.
- **Files never run in the browser.** Files are served as downloads. Only common image, audio and video types can be shown inline, with their real type, so HTML or scripts in the tray can never execute on zuNoteIT's origin.
- **Path safety.** Uploaded names are reduced to a plain file name (no `..`, no drive letters, no Windows device names), and nothing outside the tray folder can be read or deleted.
- **At rest.** The note is stored as plain text in the settings folder. Use `--ephemeral` if you send secrets. Files are ordinary files in the tray folder.

Found a problem? Please open an issue.

## Is this not what LocalSend / AirDrop / KDE Connect does?

Partly. [LocalSend](https://localsend.org) is excellent and has native apps for every platform; if you are happy installing an app on each device, use it. zuNoteIT makes a different trade:

- nothing to install on the phone, only a browser;
- a note that stays in sync live, not just one-off messages;
- one self-contained binary with no dependencies (Go standard library only).

The cost: the phone must open a page in the browser, so there is no background receive and no automatic discovery, and uploads may pause when the phone screen locks.

## Troubleshooting

- **The phone cannot open the link.** Check that both devices are on the same Wi-Fi. Guest networks often isolate devices from each other. On Windows the network profile must be *Private* and the firewall must allow zuNoteIT.
- **The QR code has the wrong address.** Start with `--ip 192.168.x.x`, or pick another address in the dropdown on the pairing screen.
- **It stopped working after a few days.** Your router gave the computer a new address. Scan the QR code again, or reserve a fixed address for the computer in the router settings.
- **iPhone photos arrive as JPEG.** When a photo is chosen from the Photos library through a browser, iOS itself may convert HEIC to JPEG. That happens before zuNoteIT sees the file. zuNoteIT stores exactly the bytes it receives and never re-encodes anything.
- **A big upload fails on iPhone.** Keep the screen on until it finishes.

## Build from source

You need Go 1.22 or newer. There are no other dependencies.

```sh
go build -o zunoteit .          # build
go test -race ./...           # run the tests
GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui" -o zunoteit.exe .   # Windows tray version
```

`-H=windowsgui` makes the Windows program start without a console window; without it a console stays open next to the tray icon. The Windows icon, version info and manifest come from the `rsrc_windows_*.syso` files, which `tools/genres.py` generates.

To build the Windows installer, install [Inno Setup](https://jrsoftware.org/isinfo.php), build the exe into `dist\zunoteit-windows-amd64.exe` as above, and compile `installer\zunoteit.iss`. The release workflow does all of this on every tag.

| File | Role |
| --- | --- |
| `main.go` | flags, config, startup banner |
| `server.go` | HTTP handlers, pairing and request checks |
| `hub.go` | live events to every connected device |
| `store.go` | the note and the tray folder, file name safety |
| `qr.go` | a small QR code encoder (no dependencies) |
| `netinfo.go` | finds the computer's address on the local network |
| `tray_windows.go` | the Windows tray: icon, menu, notifications, app window (plain Win32 calls, no dependencies) |
| `tools/`, `assets/`, `installer/` | icon and resource generators, the icon, the Inno Setup script |
| `web/` | the whole interface: one HTML file, one stylesheet, one script |

To publish a release, push a tag such as `v0.2.0`. The workflow in `.github/workflows/release.yml` builds all platforms and the Windows installer and attaches them to the release.

## Ideas for later

Optional HTTPS with a self-signed certificate, a `zunoteit.local` name so the address survives IP changes, server-side thumbnails, a menu bar icon on macOS, code signing for the Windows files, and syncing the system clipboard automatically. Contributions are welcome.

## License

MIT, see [LICENSE](LICENSE).
