<p align="center"><img src="frontend/swallow.png" width="88" alt="Rnc"></p>

# Rnc

[中文](README.md) · [Test builds](https://github.com/ZQYOS/Rnc/releases) · [Third-party notices](THIRD_PARTY_NOTICES.txt)

Send files and folders directly between macOS and Windows on a trusted local network. Pair once, then use Finder, File Explorer, drag and drop or a keyboard shortcut. No account or cloud service is required. Rnc has its own protocol and cannot exchange files with LocalSend.

![Device screen with sample devices](docs/devices.png)

## First transfer

1. **Apple silicon** — Open the DMG and drag Rnc into Applications. The app is signed locally and has not been notarized. You can build it from source below.
2. **Windows x64** — Run Rnc-Setup-x64.exe. The installer adds a Send To shortcut and offers a classic context menu command. WebView2 is required. Windows binaries are unsigned and cross-compiled. Testing on a physical Windows machine is still pending.
3. Open the Rnc window on each computer, select Add Device on one, and compare both six-digit codes before accepting on each computer. If discovery fails, use the other computer’s private IPv4 address.
4. Drop a file on the paired device. The recipient saves it automatically to Downloads/Rnc. Conflicting names get numeric suffixes. Closing the window keeps the tray process running.

The interface is currently in Chinese. In Finder use Services → 发送到 Windows（Rnc）. In Explorer use Send to → Mac (Rnc), or select 发送到 Mac（Rnc） in the classic menu. On Windows 11 this can require Show more options. The optional modern menu extension in packaging/win11 requires a separate signed MSIX build and has not been tested on Windows.

Under 设置 → 快捷发送, enable the shortcut, choose a letter and a paired device, then save. Ctrl+J is the suggested combination. It sends the current selection without confirmation when Finder or Explorer is in front. macOS may request automation access to Finder.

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

## License

[MIT](LICENSE) · [Third-party notices](THIRD_PARTY_NOTICES.txt)
