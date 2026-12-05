#!/usr/bin/env bash
# Checks the Linux files of a release (what .goreleaser-linux.yaml leaves in
# DIST) before anyone downloads them:
#
#   - SHA256SUMS-linux.txt lists the ten files, with their hashes;
#   - the program inside the .deb, the .rpm and the tarball is byte for byte
#     the vexward_<tag>_linux_<arch> download (what `vexward update` installs), and
#     so is the desktop app (vexward-app_<tag>_linux_<arch>);
#   - install.sh, run against this copy of the release, checks the signature
#     and the checksum, and refuses a swapped file or a bad signature;
#   - the .deb installs, `sudo vexward install` sets VexWard up from it, and removing
#     the package takes VexWard off the machine again.
#
#   scripts/packages-linux.sh <dist folder>
#
# A real release's checksum list is signed with the release key, and is
# checked against the key built into install.sh. A snapshot (CI) isn't
# signed: it's signed here with a throwaway key, handed to install.sh the way
# its tests can.
#
# Like the end-to-end script, it installs VexWard as root: a throwaway machine only.

set -uo pipefail
DIST=$(readlink -f "${1:?usage: packages-linux.sh <dist folder>}")
HERE=$(cd "$(dirname "$0")/.." && pwd)
WORK=$(mktemp -d /tmp/vexward-pkg.XXXXXX)
UNIT=file-access-monitor.service
PORT=18791
# This machine's own architecture, for what is run and installed here.
ME_ARCH=$(dpkg --print-architecture 2>/dev/null || echo amd64)

say()  { printf '\n\033[1m== %s\033[0m\n' "$*"; }
ok()   { printf '   \033[32mok\033[0m  %s\n' "$*"; }
fail() { printf '\n\033[31mFAILED: %s\033[0m\n' "$*" >&2; cleanup; exit 1; }
cleanup() {
  [ -n "${SERVER:-}" ] && kill "$SERVER" 2>/dev/null
  if dpkg -s a-better-antivirus >/dev/null 2>&1; then sudo apt-get remove -y -qq a-better-antivirus >/dev/null 2>&1; fi
  rm -rf "$WORK"
}
trap cleanup EXIT

say "The files"
SUMS="$DIST/SHA256SUMS-linux.txt"
[ -f "$SUMS" ] || fail "$SUMS is missing"
sed 's/^/      /' "$SUMS"
# What the release publishes, under the names it publishes them by: GoReleaser
# keeps a plain program in its build folder, and artifacts.json says where.
REL="$WORK/release"; mkdir -p "$REL"
cp "$SUMS" "$REL/"; [ -f "$SUMS.sig" ] && cp "$SUMS.sig" "$REL/"
while read -r _ name; do
  name=${name#\*}; src=""
  if [ -f "$DIST/$name" ]; then src="$DIST/$name"
  elif [[ "$name" == vexward-app_*_linux_* ]]; then
    # The desktop app: built beforehand (dist-app/), added by name (extra_files).
    src="$HERE/dist-app/vexward-app_linux_${name##*_}"
  else
    src=$(jq -r --arg n "$name" '[.[] | select(.name == $n and .path != null)][0].path // empty' "$DIST/artifacts.json")
    [ -n "$src" ] && case "$src" in /*) ;; *) src="$HERE/$src" ;; esac
  fi
  [ -n "$src" ] && [ -f "$src" ] || fail "$name is in the checksum list, but not in $DIST"
  cp "$src" "$REL/$name"
done < "$SUMS"
DIST=$REL; SUMS="$REL/SHA256SUMS-linux.txt"
BIN=$(ls "$DIST"/vexward_*_linux_amd64 2>/dev/null | head -n1)
[ -n "$BIN" ] || fail "no vexward_<tag>_linux_amd64 in $DIST"
TAG=$(basename "$BIN"); TAG=${TAG#vexward_}; TAG=${TAG%_linux_amd64}
for arch in amd64 arm64; do
  for f in "vexward_${TAG}_linux_$arch" "vexward_${TAG}_linux_$arch.tar.gz" "vexward_${TAG}_linux_$arch.deb" "vexward_${TAG}_linux_$arch.rpm" "vexward-app_${TAG}_linux_$arch"; do
    [ -f "$DIST/$f" ] || fail "$f is missing from $DIST"
    want=$(awk -v n="$f" '{ x = $2; sub(/^\*/, "", x) } x == n { print $1 }' "$SUMS")
    [ "$want" = "$(sha256sum "$DIST/$f" | cut -d' ' -f1)" ] || fail "$f: SHA256SUMS-linux.txt says '$want'"
  done
done
[ "$(grep -c . "$SUMS")" = 10 ] || fail "expected 10 files in SHA256SUMS-linux.txt, found $(grep -c . "$SUMS")"
ok "release $TAG: the program, the app, a tarball, a .deb and an .rpm for amd64 and arm64, all in the checksum list"

say "The same program in every package"
for arch in amd64 arm64; do
  want=$(sha256sum "$DIST/vexward_${TAG}_linux_$arch" | cut -d' ' -f1)
  mkdir -p "$WORK/deb-$arch" "$WORK/tar-$arch"
  dpkg-deb -x "$DIST/vexward_${TAG}_linux_$arch.deb" "$WORK/deb-$arch" || fail "can't unpack the $arch .deb"
  [ "$(sha256sum "$WORK/deb-$arch/usr/bin/vexward" | cut -d' ' -f1)" = "$want" ] || fail "/usr/bin/vexward in the $arch .deb isn't vexward_${TAG}_linux_$arch"
  [ "$(readlink "$WORK/deb-$arch/usr/bin/aba")" = /usr/bin/vexward ] || fail "/usr/bin/aba in the $arch .deb isn't a link to vexward"
  tar -xzf "$DIST/vexward_${TAG}_linux_$arch.tar.gz" -C "$WORK/tar-$arch" || fail "can't unpack the $arch tarball"
  [ "$(sha256sum "$WORK/tar-$arch/vexward" | cut -d' ' -f1)" = "$want" ] || fail "vexward in the $arch tarball isn't vexward_${TAG}_linux_$arch"
  [ -x "$WORK/tar-$arch/vexward" ] && [ -f "$WORK/tar-$arch/install.sh" ] || fail "the $arch tarball's vexward isn't executable, or install.sh is missing"
  app=$(sha256sum "$DIST/vexward-app_${TAG}_linux_$arch" | cut -d' ' -f1)
  [ "$(sha256sum "$WORK/deb-$arch/usr/lib/vexward/vexward-app" | cut -d' ' -f1)" = "$app" ] || fail "the app in the $arch .deb isn't vexward-app_${TAG}_linux_$arch"
  [ "$(sha256sum "$WORK/tar-$arch/vexward-app" | cut -d' ' -f1)" = "$app" ] && [ -x "$WORK/tar-$arch/vexward-app" ] || fail "the app in the $arch tarball isn't vexward-app_${TAG}_linux_$arch"
  if command -v rpm2cpio >/dev/null && command -v cpio >/dev/null; then
    mkdir -p "$WORK/rpm-$arch"
    (cd "$WORK/rpm-$arch" && rpm2cpio "$DIST/vexward_${TAG}_linux_$arch.rpm" | cpio -idm --quiet) || fail "can't unpack the $arch .rpm"
    [ "$(sha256sum "$WORK/rpm-$arch/usr/bin/vexward" | cut -d' ' -f1)" = "$want" ] || fail "/usr/bin/vexward in the $arch .rpm isn't vexward_${TAG}_linux_$arch"
    [ "$(sha256sum "$WORK/rpm-$arch/usr/lib/vexward/vexward-app" | cut -d' ' -f1)" = "$app" ] || fail "the app in the $arch .rpm isn't vexward-app_${TAG}_linux_$arch"
  fi
  ok "$arch: the .deb$(command -v rpm2cpio >/dev/null && echo ', the .rpm') and the tarball hold vexward_${TAG}_linux_$arch"
done
dpkg-deb -I "$DIST/vexward_${TAG}_linux_amd64.deb" | sed 's/^/      /'
"$DIST/vexward_${TAG}_linux_$ME_ARCH" --version || fail "the $ME_ARCH program doesn't run"

say "install.sh, against this copy of the release"
KEY=()
if [ ! -f "$SUMS.sig" ]; then
  # A snapshot: sign it with a throwaway key, and hand install.sh that key.
  openssl genpkey -algorithm ed25519 -out "$WORK/test.key" 2>/dev/null || fail "openssl can't make an ed25519 key"
  openssl pkey -in "$WORK/test.key" -pubout -out "$WORK/test.pub"
  openssl pkeyutl -sign -inkey "$WORK/test.key" -rawin -in "$SUMS" | base64 -w0 > "$SUMS.sig"
  KEY=(VEXWARD_RELEASE_KEY="$WORK/test.pub")
  ok "a snapshot: signed with a throwaway key for this test"
fi
serve() { # serve DIR: a web server for DIR on 127.0.0.1:PORT
  [ -n "${SERVER:-}" ] && kill "$SERVER" 2>/dev/null && sleep 0.3
  python3 -m http.server "$PORT" --bind 127.0.0.1 --directory "$1" >/dev/null 2>&1 &
  SERVER=$!
  for _ in $(seq 1 50); do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && return 0; sleep 0.1; done
  fail "the local web server didn't start"
}
run_installer() { env VEXWARD_RELEASE_URL="http://127.0.0.1:$PORT" VEXWARD_TAG="$TAG" "${KEY[@]}" VEXWARD_ARGS=--version sh "$HERE/install.sh" </dev/null; }
serve "$DIST"
out=$(run_installer 2>&1) || { echo "$out"; fail "install.sh refused the release"; }
echo "$out" | sed 's/^/      /'
grep -q "Signed with VexWard's release key" <<<"$out" && grep -q "Checksum matches" <<<"$out" || fail "install.sh didn't check the signature and the checksum"
ok "install.sh downloaded it, checked the signature and the checksum, and ran it"

cp -r "$DIST" "$WORK/swapped"; printf 'not vexward' >> "$WORK/swapped/vexward_${TAG}_linux_$ME_ARCH"
serve "$WORK/swapped"
out=$(run_installer 2>&1) && { echo "$out"; fail "install.sh ran a program that doesn't match the checksum list"; }
grep -q "doesn't match the release's signed checksum" <<<"$out" || { echo "$out"; fail "install.sh failed for another reason than the swapped file"; }
ok "a swapped program is refused: $(grep -o "The download doesn't match[^,]*" <<<"$out")"

cp -r "$DIST" "$WORK/resigned"; echo "0000000000000000000000000000000000000000000000000000000000000000  vexward_${TAG}_linux_$ME_ARCH" > "$WORK/resigned/SHA256SUMS-linux.txt"
serve "$WORK/resigned"
out=$(run_installer 2>&1) && { echo "$out"; fail "install.sh accepted a checksum list that isn't signed with the key"; }
grep -q "isn't signed with VexWard's key" <<<"$out" || { echo "$out"; fail "install.sh failed for another reason than the bad signature"; }
ok "a checksum list the signature doesn't cover is refused"
kill "$SERVER" 2>/dev/null; SERVER=""

say "The .deb: install, set up, remove"
[ -e "/etc/systemd/system/$UNIT" ] && fail "VexWard is already set up on this machine"
# A mirror can drop a dependency's file the runner's package lists still name (a 404 on
# pipewire, pulled in by the app's WebKitGTK Recommends, failed v0.11.0's check): refresh the
# lists and try again, then without the Recommends (the service doesn't need them), before
# blaming the package.
deb="$DIST/vexward_${TAG}_linux_$ME_ARCH.deb"
sudo apt-get install -y -qq "$deb" > "$WORK/apt.txt" 2>&1 ||
  { sudo apt-get update -qq >/dev/null 2>&1; sudo apt-get install -y -qq "$deb" > "$WORK/apt.txt" 2>&1; } ||
  { echo "      (WebKitGTK couldn't be fetched: installing without the Recommends)"; sudo apt-get install -y -qq --no-install-recommends "$deb" > "$WORK/apt.txt" 2>&1; } ||
  { cat "$WORK/apt.txt"; fail "the .deb didn't install"; }
grep -q "sudo vexward install" "$WORK/apt.txt" || { cat "$WORK/apt.txt"; fail "the package didn't say how to set VexWard up"; }
[ "$(dpkg-query -W -f '${Status}' a-better-antivirus)" = "install ok installed" ] || fail "dpkg doesn't list the package as installed"
[ "$(readlink -f "$(command -v vexward)")" = /usr/bin/vexward ] || fail "vexward on the PATH isn't the package's: $(command -v vexward)"
ok "installed: $(dpkg-query -W -f '${Package} ${Version}' a-better-antivirus), /usr/bin/vexward"
sudo vexward install --yes --preset balanced --learning 0 --auto-update=false > "$WORK/install.txt" 2>&1 || { cat "$WORK/install.txt"; fail "sudo vexward install from the package"; }
[ "$(systemctl is-active "$UNIT")" = active ] || fail "the service isn't running after setting up from the package"
# The desktop app, from the package: in the program folder, with its launcher entry.
if [ -s /usr/lib/vexward/vexward-app ]; then
  cmp -s /usr/lib/vexward/vexward-app /usr/local/lib/file-access-monitor/vexward-app || { cat "$WORK/install.txt"; fail "sudo vexward install didn't put the package's app in place"; }
  grep -q "^Exec=/usr/local/lib/file-access-monitor/vexward-app --elevate" /usr/local/share/applications/vexward.desktop || fail "no launcher entry for the app"
  [ -s /usr/local/share/icons/hicolor/256x256/apps/vexward.png ] || fail "no icon for the app"
  ok "the app is installed from the package, with its launcher entry and icon"
fi
sudo vexward doctor | sed 's/^/      /'
ok "set up from the package: the service runs"
sudo apt-get remove -y -qq a-better-antivirus > "$WORK/remove.txt" 2>&1 || { cat "$WORK/remove.txt"; fail "removing the package"; }
sed 's/^/      /' "$WORK/remove.txt"
left=()
for p in "/etc/systemd/system/$UNIT" /usr/local/lib/file-access-monitor /usr/local/bin/vexward /usr/bin/vexward /run/file-access-monitor /sys/fs/cgroup/file-access-monitor.frozen \
  /usr/lib/vexward /usr/local/share/applications/vexward.desktop /usr/share/polkit-1/actions/com.fileaccessmonitor.vexward.policy /usr/local/share/icons/hicolor/256x256/apps/vexward.png /run/file-access-monitor-app; do
  { [ -e "$p" ] || [ -L "$p" ]; } && left+=("$p")
done
[ "${#left[@]}" = 0 ] || fail "left behind after removing the package: ${left[*]}"
[ "$(systemctl is-active "$UNIT" 2>/dev/null)" = active ] && fail "the service still runs after removing the package"
ok "removing the package took VexWard off the machine (alert history stays in /var/lib/file-access-monitor until purged)"
sudo rm -rf /var/lib/file-access-monitor

printf '\n\033[32mThe Linux release files check out.\033[0m\n'
