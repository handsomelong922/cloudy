#!/usr/bin/env bash
# Run without release credentials. MyGo builds the installers and its file
# list; the Windows updater archive uses exactly that installed payload.
set -euo pipefail
unset MYGO_UPDATER_PRIVATE_KEY MYGO_UPDATER_DELTA_FEEDS
version="$(jq -er .version mygo.json)"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
out="$(jq -er .out mygo.json)"
mkdir -p release-assets

cp unm-helper/dist/unm-helper.exe resources/unm-helper.exe
trap 'rm -f resources/unm-helper.exe resources/unm-helper' EXIT
go tool mygo build -platform windows/amd64
win="$out/windows-amd64"
installer="$(find "$win" -maxdepth 1 -type f -name '*setup*.exe' -print -quit)"
test -s "$installer"
7z l -tNsis "$installer" > "${RUNNER_TEMP:-/tmp}/cloudy-nsis-contents.txt"
grep -qi 'unm-helper.exe' "${RUNNER_TEMP:-/tmp}/cloudy-nsis-contents.txt"
cp "$installer" release-assets/Cloudy-UNM-windows-amd64-setup.exe
(
  cd "$win"
  test -s .mygo-files
  grep -qx 'unm-helper.exe' .mygo-files
  awk 'length($0)==0 || /^\./ || /[\/\\]/ { bad=1 } END { exit bad }' .mygo-files
  { cat .mygo-files; printf '.mygo-files\n'; } |
    tar -czf "../../release-assets/cloudy-$version-windows-amd64.tar.gz" --verbatim-files-from -T -
)
rm resources/unm-helper.exe

install -m 755 unm-helper/dist/unm-helper resources/unm-helper
go tool mygo build -platform linux/amd64
linux="$out/linux-amd64"
deb="$(find "$linux" -maxdepth 1 -type f -name '*.deb' -print -quit)"
test -s "$deb"
test "$(dpkg-deb -f "$deb" Architecture)" = amd64
dpkg-deb -f "$deb" Depends | grep -F 'libgtk-4-1 (>= 4.14)'
dpkg-deb -c "$deb" > "${RUNNER_TEMP:-/tmp}/cloudy-deb-contents.txt"
grep -q 'unm-helper' "${RUNNER_TEMP:-/tmp}/cloudy-deb-contents.txt"
cp "$deb" release-assets/Cloudy-UNM-linux-amd64.deb
cp "$linux/cloudy-$version-linux-amd64.tar.gz" release-assets/
for target in windows-amd64 linux-amd64; do
  tar -tzf "release-assets/cloudy-$version-$target.tar.gz" > "${RUNNER_TEMP:-/tmp}/cloudy-$target-archive.txt"
  grep -q 'unm-helper' "${RUNNER_TEMP:-/tmp}/cloudy-$target-archive.txt"
  grep -q '^\.mygo-files$' "${RUNNER_TEMP:-/tmp}/cloudy-$target-archive.txt"
done
