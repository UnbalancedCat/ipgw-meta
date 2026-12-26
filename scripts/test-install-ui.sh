#!/usr/bin/env bash
# Offline tests for how install-ui.sh handles a running desktop client. A small
# stand-in program plays the client, and curl serves a local fake release.
set -euo pipefail
umask 077

repository_root=$(cd "$(dirname "$0")/.." && pwd -P)
installer="$repository_root/install-ui.sh"
if [[ $(id -u) -eq 0 ]]; then
    echo "run this test as a regular user" >&2
    exit 2
fi
work=$(mktemp -d "${TMPDIR:-/tmp}/ipgw-install-ui.XXXXXX")
work=$(cd "$work" && pwd -P)
cleanup() {
    # Clients exit when their own fixture disappears. Never signal saved PIDs.
    rm -rf "$work"
}
trap cleanup EXIT

platform=linux
archive=ipgw-gui-linux-amd64.tar.gz
if [[ $(uname -s) == Darwin ]]; then
    platform=darwin
    archive=ipgw-gui-darwin-arm64.zip
fi

mkdir -p "$work/src" "$work/old" "$work/new" "$work/release" "$work/bin"
cat >"$work/src/main.go" <<'EOF'
package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var version string

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--help" {
		if os.Getenv("IPGW_TEST_OLD_HELP") == "" {
			fmt.Println("  -show\n  -minimized")
		}
		return
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	dir := os.Getenv("IPGW_TEST_DIR")
	if dir == "" {
		os.Exit(2)
	}
	write := func(name, text string) {
		file, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			panic(err)
		}
		defer file.Close()
		fmt.Fprintln(file, text)
	}
	if version == "new" {
		if os.Getenv("IPGW_TEST_FAIL_START") != "" {
			write("failed", "start")
			os.Exit(1)
		}
		cwd, err := os.Getwd()
		if err != nil {
			panic(err)
		}
		write("cwd", cwd)
		write("config", os.Getenv("IPGW_CONFIG"))
	}
	write("pids", fmt.Sprint(os.Getpid()))
	write("log", strings.Join(append([]string{"start", version, os.Getenv("IPGW_TEST_MARK")}, os.Args[1:]...), "|"))
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	timeout := time.After(2 * time.Minute)
	for {
		select {
		case <-stop:
			write("stopped", fmt.Sprint(os.Getpid()))
			if os.Getenv("IPGW_TEST_IGNORE_TERM") != "" {
				continue
			}
			write("log", "stop|"+version)
			return
		case <-tick.C:
			if _, err := os.Stat(filepath.Join(dir, "user-quit")); err == nil {
				return
			}
			if _, err := os.Stat(dir); err != nil {
				return
			}
		case <-timeout:
			return
		}
	}
}
EOF
(cd "$work/src" && GOTOOLCHAIN=local GO111MODULE=off go build -ldflags "-X main.version=old" -o "$work/old/ipgw-gui" main.go)
(cd "$work/src" && GOTOOLCHAIN=local GO111MODULE=off go build -ldflags "-X main.version=new" -o "$work/new/ipgw-gui" main.go)

if [[ $platform == darwin ]]; then
    mkdir -p "$work/new/IPGW-Meta.app/Contents/MacOS"
    mv "$work/new/ipgw-gui" "$work/new/IPGW-Meta.app/Contents/MacOS/ipgw-gui"
    (cd "$work/new" && zip -qr "$work/release/$archive" IPGW-Meta.app)
else
    tar -czf "$work/release/$archive" -C "$work/new" ./ipgw-gui
fi
if command -v sha256sum >/dev/null 2>&1; then
    (cd "$work/release" && sha256sum "$archive" >SHA256SUMS)
else
    (cd "$work/release" && shasum -a 256 "$archive" >SHA256SUMS)
fi

cat >"$work/bin/curl" <<'EOF'
#!/usr/bin/env bash
set -eu
output=
url=
while (($# > 0)); do
    case "$1" in
        -o) output=$2; shift ;;
        https://*) url=$1 ;;
    esac
    shift
done
name=${url##*/}
if [[ $name != SHA256SUMS && -n ${IPGW_TEST_FAIL_DOWNLOAD:-} ]]; then
    exit 22
fi
cp "$IPGW_TEST_RELEASE/$name" "$output"
EOF
# Only expose clients from this case, even on a machine with a real client.
cat >"$work/bin/pgrep" <<'EOF'
#!/usr/bin/env bash
[[ -z ${IPGW_TEST_SCAN_ERROR:-} ]] || exit 2
[[ -f $IPGW_TEST_DIR/pids ]] || exit 1
status=1
while read -r pid; do
    if kill -0 "$pid" 2>/dev/null; then
        printf '%s\n' "$pid"
        status=0
    fi
done <"$IPGW_TEST_DIR/pids"
exit "$status"
EOF
cat >"$work/bin/pkill" <<'EOF'
#!/usr/bin/env bash
touch "$IPGW_TEST_DIR/batch-stop"
exit 1
EOF
# Report a window manager without any client window, as for a tray-only client.
cat >"$work/bin/xprop" <<'EOF'
#!/usr/bin/env bash
if [[ -n ${IPGW_TEST_UNKNOWN_PID:-} ]]; then
    if [[ $* == *-root* ]]; then
        echo '_NET_CLIENT_LIST(WINDOW): window id # 0x1234'
    else
        echo '_NET_WM_PID: not found.'
    fi
elif [[ -n ${IPGW_TEST_TRAY:-} ]]; then
    echo '_NET_CLIENT_LIST(WINDOW): window id # '
fi
EOF
# Simulate the current macOS GUI session without invoking LaunchServices.
cat >"$work/bin/launchctl" <<'EOF'
#!/usr/bin/env bash
[[ $1 == managername ]] || exit 1
echo Aqua
EOF
cat >"$work/bin/osascript" <<'EOF'
#!/usr/bin/env bash
[[ $1 == -l && $2 == JavaScript ]] || exit 1
if [[ -z ${IPGW_TEST_HIDE_APP:-} && -f $IPGW_TEST_DIR/pids ]]; then cat "$IPGW_TEST_DIR/pids"; fi
EOF
cat >"$work/bin/open" <<'EOF'
#!/usr/bin/env bash
[[ $1 == -n && $3 == --args ]] || exit 1
app=$2
shift 3
"$app/Contents/MacOS/ipgw-gui" "$@" >/dev/null 2>&1 </dev/null &
EOF
# Linux races happen after the old process has been identified, as the
# replacement arrives. Synchronize with the actual rename, not a fixed sleep.
export IPGW_TEST_MV="$(command -v mv)"
cat >"$work/bin/mv" <<'EOF'
#!/usr/bin/env bash
set -eu
"$IPGW_TEST_MV" "$@"
dir=$IPGW_TEST_DIR
[[ ${!#} == "$dir/bin/ipgw-gui" ]] || exit 0
case ${IPGW_TEST_ON_SWAP:-} in
    lost_cwd) rmdir "$dir/old cwd" ;;
    quit)
        read -r old <"$dir/pids"
        touch "$dir/user-quit"
        for ((i=0; i<50; i++)); do
            if [[ ! -e /proc/$old ]]; then exit 0; fi
            sleep 0.1
        done
        exit 1 ;;
    competitor)
        IPGW_TEST_MARK=racing "$dir/bin/ipgw-gui" --config race.yaml </dev/null >/dev/null 2>&1 &
        for ((i=0; i<50; i++)); do
            if grep -Fq 'start|new|racing' "$dir/log"; then exit 0; fi
            sleep 0.1
        done
        exit 1 ;;
esac
EOF
chmod 700 "$work/bin/"*

# Each case runs in its own directory with its own client.
fail() {
    echo "FAIL $case_name: $1" >&2
    sed 's/^/    /' "$dir/output" "$dir/log" >&2 2>/dev/null || true
    exit 1
}
start_client() {
    mkdir -p "$(dirname "$1")"
    local attempt count=0
    if [[ ! -f $1 ]]; then cp "$work/old/ipgw-gui" "$1"; fi
    if [[ -f $dir/log ]]; then count=$(wc -l <"$dir/log"); fi
    IPGW_TEST_MARK="kept value" "$@" >/dev/null 2>&1 </dev/null &
    old_pid=$!
    for ((attempt = 0; attempt < 50; attempt++)); do
        if [[ -s $dir/log ]] && (( $(wc -l <"$dir/log") > count )); then return; fi
        sleep 0.1
    done
    fail "the old client did not start"
}
run_installer() {
    bash "$installer" --version ui-v9.9.9 --bin-dir "$dir/bin" --app-dir "$dir/Applications" "$@" \
        >"$dir/output" 2>&1 </dev/null
}
expect_log() {
    local expected attempt
    expected=$(printf '%s\n' "$@")
    for ((attempt = 0; attempt < 30; attempt++)); do
        if [[ $(cat "$dir/log" 2>/dev/null || true) == "$expected" ]]; then return; fi
        sleep 0.1
    done
    fail "expected client log: $*"
}
expect_output() {
    grep -Fq "$1" "$dir/output" || fail "expected output: $1"
}

old_started='start|old|kept value'
case_restart() {
    if [[ $platform == linux ]]; then
        start_client "$target" --minimized --config "a b.yaml"
        run_installer || fail "the installer failed"
        expect_log "$old_started|--minimized|--config|a b.yaml" 'stop|old' \
            'start|new||--show|--config|a b.yaml'
    else
        start_client "$target"
        run_installer || fail "the installer failed"
        expect_log "$old_started" 'stop|old' 'start|new||--show'
    fi
    expect_output "Started IPGW-Meta ui-v9.9.9."
}
case_tray() {
    export IPGW_TEST_TRAY=1
    start_client "$target" --show
    run_installer || fail "the installer failed"
    expect_log "$old_started|--show" 'stop|old' 'start|new||--minimized'
}
case_not_running() {
    run_installer || fail "the installer failed"
    [[ -x $target ]] || fail "the client was not installed"
    sleep 1
    [[ ! -e $dir/log ]] || fail "the client was started"
}
case_launch() {
    run_installer --launch || fail "the installer failed"
    expect_log 'start|new||--show'
}
case_no_launch() {
    start_client "$target"
    run_installer --no-launch || fail "the installer failed"
    expect_output "restart it manually"
    expect_log "$old_started"
}
case_remote_shell() {
    start_client "$target"
    unset DISPLAY
    SSH_CONNECTION=fixture run_installer || fail "the installer failed"
    expect_output "restart it manually"
    expect_log "$old_started"
}
case_failed_download() {
    start_client "$target"
    if IPGW_TEST_FAIL_DOWNLOAD=1 run_installer; then fail "the installer succeeded"; fi
    expect_log "$old_started"
}
case_other_directory() {
    start_client "$dir/elsewhere/ipgw-gui"
    run_installer || fail "the installer failed"
    sleep 1
    expect_log "$old_started"
}

case_two_sessions() {
    DISPLAY=:other XDG_SESSION_ID=other start_client "$target" --config other.yaml
    local foreign_pid=$old_pid
    ln "$target" "$dir/foreign"
    start_client "$target" --config current.yaml
    run_installer || fail "the installer failed"
    expect_log "$old_started|--config|other.yaml" "$old_started|--config|current.yaml" \
        'stop|old' 'start|new||--show|--config|current.yaml'
    [[ $(cat "$dir/stopped") == "$old_pid" ]] || fail "wrong session stopped"
    [[ /proc/$foreign_pid/exe -ef "$dir/foreign" ]] || fail "other session lost its client"
}
case_ambiguous() {
    start_client "$target" --config first.yaml
    start_client "$target" --config second.yaml
    run_installer --launch || fail "the installer failed"
    expect_log "$old_started|--config|first.yaml" "$old_started|--config|second.yaml"
    [[ ! -e $dir/stopped ]] || fail "ambiguous clients were stopped"
    expect_output "restart it manually"
}
case_relative() {
    # The installer's ./bin and the client's ./config live in different places.
    local cwd="$dir/old working directory"
    mkdir -p "$cwd"
    cd "$cwd"
    touch "a b.yaml"
    start_client "$target" --config "a b.yaml" --keepalive
    cd "$dir"
    bash -s -- --version ui-v9.9.9 --bin-dir ./bin <"$installer" >"$dir/output" 2>&1 ||
        fail "stdin installer failed"
    expect_log "$old_started|--config|a b.yaml|--keepalive" 'stop|old' \
        'start|new||--show|--config|a b.yaml|--keepalive'
    [[ $(cat "$dir/cwd") == "$cwd" ]] || fail "working directory changed"
}
case_env_config() {
    IPGW_CONFIG="$dir/a b.yaml" start_client "$target"
    run_installer || fail "the installer failed"
    expect_log "$old_started" 'stop|old' 'start|new||--show'
    [[ $(cat "$dir/config") == "$dir/a b.yaml" ]] || fail "config path was lost"
}
case_quit() {
    start_client "$target"
    IPGW_TEST_ON_SWAP=quit run_installer || fail "installation failed"
    [[ -e $dir/user-quit && ! -e /proc/$old_pid ]] || fail "the user did not exit"
    expect_log "$old_started"
}
case_competitor() {
    start_client "$target"
    IPGW_TEST_ON_SWAP=competitor run_installer || fail "installation failed"
    expect_log "$old_started" 'start|new|racing|--config|race.yaml'
    [[ ! -e $dir/stopped ]] || fail "a concurrent launch was interrupted"
}
case_lost_cwd() {
    mkdir "$dir/old cwd"
    cd "$dir/old cwd"
    start_client "$target" --config relative.yaml
    cd "$dir"
    IPGW_TEST_ON_SWAP=lost_cwd run_installer || fail "installation failed"
    [[ ! -d $dir/'old cwd' ]] || fail "old working directory was not removed"
    expect_log "$old_started|--config|relative.yaml"
    expect_output "restart it manually"
}
case_stubborn() {
    IPGW_TEST_IGNORE_TERM=1 start_client "$target"
    ln "$target" "$dir/stubborn"
    run_installer || fail "installation failed"
    expect_output "restart it manually"
    expect_log "$old_started"
    [[ $(cat "$dir/stopped") == "$old_pid" && /proc/$old_pid/exe -ef $dir/stubborn ]] ||
        fail "old client must receive one TERM and remain alive"
}
case_unknown_pid() {
    start_client "$target"
    IPGW_TEST_UNKNOWN_PID=1 run_installer || fail "installation failed"
    expect_log "$old_started" 'stop|old' 'start|new||--show'
}
case_old_help() {
    start_client "$target" --show
    IPGW_TEST_OLD_HELP=1 run_installer || fail "installation failed"
    expect_log "$old_started|--show" 'stop|old' 'start|new|'
}
case_wayland() {
    # The mock X11 utility reports a tray, but Wayland cannot use this hint.
    export WAYLAND_DISPLAY=wayland-test IPGW_TEST_TRAY=1
    start_client "$target"
    run_installer || fail "the installer failed"
    expect_log "$old_started" 'stop|old' 'start|new||--show'
}
case_unverified_mac() {
    start_client "$target"
    IPGW_TEST_HIDE_APP=1 run_installer || fail "the installer failed"
    expect_output "restart it manually"
    expect_log "$old_started"
}
case_conflict() {
    local status=0
    run_installer --no-launch --launch || status=$?
    [[ $status == 2 && ! -e $target ]] || fail "conflicting options were accepted"
}
case_remote_launch() {
    start_client "$target"
    SSH_CONNECTION=fixture run_installer --launch || fail "installation failed"
    expect_log "$old_started"
}
case_scan_error() {
    start_client "$target"
    IPGW_TEST_SCAN_ERROR=1 run_installer --launch || fail "installation failed"
    expect_log "$old_started"
}
case_failed_start() {
    start_client "$target"
    IPGW_TEST_FAIL_START=1 run_installer || fail "a restart failure masked a successful install"
    expect_log "$old_started" 'stop|old'
    [[ -s $dir/failed ]] || fail "restart not attempted"
    expect_output "restart could not be confirmed"
    if grep -q 'Started IPGW-Meta' "$dir/output"; then fail "false start confirmation"; fi
}
case_marker() {
    local cache="$XDG_CACHE_HOME" start mode=--minimized
    start_client "$target"
    if [[ $platform == darwin ]]; then
        cache="$HOME/Library/Caches"
        start=$(LC_ALL=C ps -p "$old_pid" -o lstart= | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')
    else
        start=$(awk '{ print $22 }' "/proc/$old_pid/stat")
    fi
    if [[ $case_name == stale_marker ]]; then
        start=stale
        mode=--show
        export IPGW_TEST_TRAY=1
    fi
    mkdir -p "$cache/ipgw-meta/upgrade"
    printf '%s\n' "$start" >"$cache/ipgw-meta/upgrade/tray-$old_pid"
    run_installer || fail "installation failed"
    expect_log "$old_started" 'stop|old' "start|new||$mode"
}
case_stale_marker() {
    case_marker
}

run_case() {
    case_name=$1
    dir="$work/$case_name"
    mkdir -p "$dir/home"
    target="$dir/bin/ipgw-gui"
    if [[ $platform == darwin ]]; then
        target="$dir/Applications/IPGW-Meta.app/Contents/MacOS/ipgw-gui"
    fi
    export HOME="$dir/home" XDG_DATA_HOME="$dir/home/data" XDG_CONFIG_HOME="$dir/home/config"
    export XDG_CACHE_HOME="$dir/home/cache"
    export IPGW_TEST_DIR="$dir" IPGW_TEST_RELEASE="$work/release" PATH="$work/bin:$PATH" DISPLAY=:ipgw-test
    export XDG_SESSION_ID=current
    unset WAYLAND_DISPLAY SSH_CONNECTION SSH_TTY SSH_CLIENT IPGW_CONFIG IPGW_TEST_MARK
    "case_$case_name"
    [[ ! -e $dir/batch-stop ]] || fail "the installer tried to stop clients by name"
    echo "ok   $case_name"
}

cases=(restart not_running launch no_launch remote_shell failed_download other_directory
       conflict remote_launch scan_error failed_start marker stale_marker)
if [[ $platform == linux ]]; then
    cases+=(tray two_sessions ambiguous relative env_config wayland
            quit competitor lost_cwd stubborn unknown_pid old_help)
else
    cases+=(unverified_mac)
fi
jobs=()
for name in "${cases[@]}"; do
    (trap - EXIT; run_case "$name") &
    jobs+=("$!")
done
status=0
for job in "${jobs[@]}"; do
    wait "$job" || status=1
done
exit "$status"
