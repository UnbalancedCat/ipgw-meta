#!/usr/bin/env bash
# Offline Linux harness. All executables and installation paths are disposable.
set -euo pipefail
[[ "$(uname)" == Linux && "$EUID" != 0 ]] || exit 77
root="$(mktemp -d)"
trap 'for pid in $(jobs -pr); do kill "$pid" 2>/dev/null || true; done; rm -rf "$root"' EXIT
export XDG_DATA_HOME="$root/data" XDG_CONFIG_HOME="$root/config"
export HOME="$root" XDG_CACHE_HOME="$root/cache" DISPLAY=:815
unset WAYLAND_DISPLAY SSH_TTY SSH_CONNECTION XDG_SESSION_ID
mkdir -p "$root/bin" "$root/unrelated" "$XDG_CACHE_HOME/ipgw-meta"
BIN_DIR="$root/bin"
APP_DIR="$root/Applications"
TMP_DIR="$root/tmp"
GOOS=linux
GOARCH=amd64
BIN_DIR_EXPLICIT=1
# Exercise the actual functions without invoking release discovery.
source <(sed -n '/^gui_pid=$/,/^install_web() {/p' install-ui.sh | sed '$d' | sed "s|/usr/bin/ipgw-gui|$root/system/ipgw-gui|g")
download_and_verify() {
  mkdir -p "$TMP_DIR"
  tar -czf "$TMP_DIR/$1" -C "$root" ipgw-gui
}
cat > "$root/ipgw-gui" <<'EOF'
#!/bin/sh
echo "$$" > "$HOME/child"
echo "$1" > "$HOME/mode"
exec sleep 3
EOF
chmod 755 "$root/ipgw-gui"
cp /bin/sleep "$root/unrelated/ipgw-gui"
"$root/unrelated/ipgw-gui" 60 &
other=$!
install_gui
[[ ! -e "$root/mode" ]]
for mode in --show --minimized; do
  cp /bin/sleep "$BIN_DIR/ipgw-gui"
  "$BIN_DIR/ipgw-gui" 60 &
  pid=$!
  if [[ "$mode" == --minimized ]]; then touch "$XDG_CACHE_HOME/ipgw-meta/tray-$pid"; fi
  install_gui
  [[ "$(cat "$root/mode")" == "$mode" ]]
  kill -0 "$other"
  child="$(cat "$root/child")"
  kill -HUP "$child"
  sleep 0.1
  kill -0 "$child"
  [[ ! -f "$XDG_CACHE_HOME/ipgw-meta/tray-$pid" ]]
  rm "$root/mode"
done
cp /bin/sleep "$BIN_DIR/ipgw-gui"
"$BIN_DIR/ipgw-gui" 60 &
old=$!
sleep 0.1
DISPLAY=:816 remember_gui "$BIN_DIR/ipgw-gui"
[[ -z "$gui_pid" ]]
SSH_CONNECTION=fixture remember_gui "$BIN_DIR/ipgw-gui"
[[ -z "$gui_pid" ]]
remember_gui "$BIN_DIR/ipgw-gui"
[[ "$gui_pid" == "$old" ]]
gui_identity=changed
restore_gui "$BIN_DIR/ipgw-gui"
kill -0 "$old"
[[ ! -e "$root/mode" ]]
"$BIN_DIR/ipgw-gui" 60 &
second=$!
sleep 0.1
remember_gui "$BIN_DIR/ipgw-gui"
[[ -z "$gui_pid" ]]
kill "$second"
wait "$second" || true
# Refused authorization must leave the current instance alive.
BIN_DIR_EXPLICIT=0
has_checksum_asset() { return 0; }
dpkg-deb() { echo 1; }
run_privileged() { return 1; }
set +e
(set -e; install_gui)
result=$?
set -e
[[ "$result" != 0 ]]
kill -0 "$old"
kill -0 "$other"
[[ ! -e "$root/mode" ]]
# Successful simulated APT migration. No system package or system binary is used.
mkdir -p "$root/system"
run_privileged() { cp "$root/ipgw-gui" "$root/system/ipgw-gui"; }
dpkg-query() { echo 2; }
set +e
(set -e; install_gui)
result=$?
set -e
[[ "$result" != 0 && ! -e "$root/mode" ]]
kill -0 "$old"
dpkg-query() { echo 1; }
install_gui
[[ "$(cat "$root/mode")" == --show ]]
kill -0 "$other"
echo "Linux upgrade scenarios passed"

# Simulate macOS process reporting and Launch Services. Keep real process
# termination isolated to a child that this fixture started.
GOOS=darwin
GOARCH=arm64
mac_exe="$APP_DIR/IPGW-Meta.app/Contents/MacOS/ipgw-gui"
mkdir -p "$(dirname "$mac_exe")"
cp /bin/sleep "$mac_exe"
"$mac_exe" 60 &
mac_pid=$!
pgrep() { echo "$mac_pid"; }
ps() { echo "$mac_exe"; }
stat() { echo "$EUID"; }
launchctl() { echo Aqua; }
open() { printf '%s\n' "$*" > "$root/open"; }
unzip() {
  mkdir -p "$TMP_DIR/gui/IPGW-Meta.app/Contents/MacOS"
  cp "$root/ipgw-gui" "$TMP_DIR/gui/IPGW-Meta.app/Contents/MacOS/ipgw-gui"
}
# The replacement can fail after moving the old bundle aside.
mv() {
  if [[ "$1" == */new.app ]]; then return 1; fi
  command mv "$@"
}
set +e
(set -e; install_gui)
result=$?
set -e
[[ "$result" != 0 && ! -e "$root/open" ]]
cmp /bin/sleep "$mac_exe"
kill -0 "$mac_pid"
unset -f mv
install_gui
[[ "$(cat "$root/open")" == "$APP_DIR/IPGW-Meta.app --args --show" ]]
kill -0 "$other"
echo "Simulated macOS upgrade passed"
