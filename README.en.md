[![Rnc · Select. Send. Done.](website/banner.jpg)](https://zqyos.github.io/Rnc/)

# Rnc

[![Build](https://github.com/ZQYOS/Rnc/actions/workflows/build.yml/badge.svg)](https://github.com/ZQYOS/Rnc/actions/workflows/build.yml) [![Release](https://img.shields.io/github/v/release/ZQYOS/Rnc?include_prereleases)](https://github.com/ZQYOS/Rnc/releases) [![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[中文](README.md) · [Test builds](https://github.com/ZQYOS/Rnc/releases) · [Third-party notices](THIRD_PARTY_NOTICES.txt) · [Website](https://zqyos.github.io/Rnc/) · [Issues](https://github.com/ZQYOS/Rnc/issues)

Send files and folders directly between macOS and Windows on a trusted local network. Pair once, then use Finder, File Explorer, drag and drop or a keyboard shortcut. No account or cloud service is required. Rnc has its own protocol and cannot exchange files with LocalSend.

**v0.5.3 Beta** · [macOS · Apple silicon](https://github.com/ZQYOS/Rnc/releases/download/v0.5.3/Rnc-macOS-arm64.dmg) · [Windows · x64](https://github.com/ZQYOS/Rnc/releases/download/v0.5.3/Rnc-Setup-x64.exe) · [SHA256](https://github.com/ZQYOS/Rnc/releases/download/v0.5.3/SHA256SUMS)

![Rnc · Ctrl+Shift+J](website/demo.gif)

Simulated transfer using sample devices. Timing is illustrative.

## First transfer

1. **Apple silicon** — Open the DMG and drag Rnc into Applications. The app is signed locally and has not been notarized. You can build it from source below.
2. **Windows x64** — Run Rnc-Setup-x64.exe. The installer adds a Send To shortcut and offers a classic context menu command. WebView2 is required. Earlier builds were tested on Windows. The new v0.5.3 shortcuts still need testing on a physical PC. The installer is unsigned.
3. Open the Rnc window on each computer, select Add Device on one, and compare both six-digit codes before accepting on each computer. If discovery fails, use the other computer’s private IPv4 address.
4. Drop a file on the paired device. The recipient saves it automatically to Downloads/Rnc. Conflicting names get numeric suffixes. Closing the window keeps the tray process running.

The interface follows your system language. Choose English or 简体中文 in Settings → Language. In Finder use Services → Send to Windows (Rnc). In Explorer use Send to → Mac (Rnc), or select Send to Mac (Rnc) in the classic menu. On Windows 11 this can require Show more options. The optional modern menu extension in packaging/win11 requires a separate signed MSIX build and has not been tested on Windows.

In Settings → Quick send, turn on **Enable global shortcut**. Choose modifiers and a key from the menus, or click **Record** and press a combination such as Ctrl+Shift+J. Escape cancels recording. Choose a paired device and save. The default is Ctrl+J. The shortcut works globally. It sends a foreground Finder or Explorer selection immediately. Otherwise a system picker opens (files only on Windows). Cancel to send nothing. Avoid shortcuts used by other apps. macOS may ask for Finder automation access.

![Quick send settings](docs/settings-en.png)

## Privacy and limits

- Use only on trusted private networks. Discovery broadcasts the device name, platform, device category and certificate fingerprint over UDP 42438. Private visibility disables public announcements and new pairing. TCP 42438 carries TLS transfers. Do not forward these ports to the internet.
- Only pair devices you trust. The receiver automatically accepts files from paired devices. Use a dedicated download directory. Revoke trust on both computers when needed.
- Keep config.json private. It contains your device key. Logs and history may reveal file names. Never attach these files to public issues.
- Transfers preserve file content and folder structure. Symbolic links, permissions, resource forks and extended attributes are unsupported. Retries can resume short interruptions within a session. Restart interrupted transfers after exiting Rnc.

## Build on macOS

Install Go 1.26+, Node.js 22.12+, npm, Python 3, Xcode Command Line Tools and NSIS (brew install makensis).

```sh
./build.sh
go test -race ./...
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
```

Build the frontend before invoking Go directly. Outputs are written to dist. The macOS app targets the build machine’s architecture. The Windows installer targets x64.

## Using Rnc alongside Oink

[Oink](https://github.com/oinkvm/oink) lets you share a keyboard, mouse and clipboard between a Mac and a Windows PC. You can also drag files between the two computers.

Already selected a folder in Finder or File Explorer? Right-click to send it with Rnc. If you often send files to the same computer, bind a shortcut to that device and press it to send your selection. The apps work independently, so pair your computers in Rnc separately.

## License

[MIT](LICENSE) · [Third-party notices](THIRD_PARTY_NOTICES.txt)
