#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
(cd frontend && npm ci --ignore-scripts --no-audit --no-fund && npm run build)
mkdir -p dist/Rnc.app/Contents/{MacOS,Resources} dist/windows
install -m 644 packaging/systray-LICENSE.txt dist/Rnc.app/Contents/Resources/systray-LICENSE.txt
install -m 644 packaging/systray-LICENSE.txt dist/windows/systray-LICENSE.txt
install -m 644 THIRD_PARTY_NOTICES.txt dist/Rnc.app/Contents/Resources/THIRD_PARTY_NOTICES.txt
install -m 644 THIRD_PARTY_NOTICES.txt dist/windows/THIRD_PARTY_NOTICES.txt
./packaging/icons/build.sh
cp packaging/icons/Rnc.icns dist/Rnc.app/Contents/Resources/
cp packaging/Info.plist dist/Rnc.app/Contents/
go build -tags production -trimpath -ldflags="-s -w" -o dist/Rnc.app/Contents/MacOS/Rnc .
codesign --force --sign - dist/Rnc.app
codesign --verify --strict dist/Rnc.app
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags production -trimpath -ldflags="-s -w -H windowsgui" -o dist/windows/Rnc.exe .
python3 tests/check-windows-icon.py dist/windows/Rnc.exe
makensis -V2 packaging/setup.nsi
stage=$(mktemp -d)
trap 'python3 -c "import shutil,sys;shutil.rmtree(sys.argv[1])" "$stage"' EXIT
ditto dist/Rnc.app "$stage/Rnc.app"
ln -s /Applications "$stage/Applications"
hdiutil create -ov -fs HFS+ -volname Rnc -srcfolder "$stage" -format UDZO "dist/Rnc-macOS-$(go env GOARCH).dmg"
