#!/bin/sh
# Builds what a tester needs into dist: EON-windows.zip, and EON.apk with "android".
# Needs Go, Godot 4.8 with its export templates as "godot" (or $GODOT), and zip. On
# Windows, run it in Git Bash. Android also needs the Android SDK and a keystore set
# up in Godot's editor settings.
set -eu
cd "$(dirname "$0")/.."
godot=${GODOT:-godot}
out=dist/EON
rm -rf dist
mkdir -p "$out"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$out/eon-server.exe" ./cmd/server
"$godot" --headless --path viewer --import
"$godot" --headless --path viewer --export-release Windows "../$out/EON.exe"
test -s "$out/EON.exe"
cp alpha/start-server.bat alpha/host-lan.bat viewer/fonts/OFL.txt "$out/"
# Notepad needs the mark at the start to read Thai.
{ printf '\357\273\277'; cat alpha/README.txt; } >"$out/README.txt"
(cd dist && zip -qr EON-windows.zip EON)
if [ "${1:-}" = android ]; then
	"$godot" --headless --path viewer --export-debug Android ../dist/EON.apk
	test -s dist/EON.apk
fi
ls -l dist
