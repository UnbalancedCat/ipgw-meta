#!/usr/bin/env bash
set -euo pipefail
umask 022

REPO="UnbalancedCat/ipgw-meta"
COMPONENT="gui"
VERSION="${IPGW_UI_VERSION:-}"
BIN_DIR_EXPLICIT=0
if [[ -n "${IPGW_UI_BIN_DIR:-}" ]]; then
  BIN_DIR_EXPLICIT=1
fi
BIN_DIR="${IPGW_UI_BIN_DIR:-$HOME/.local/bin}"
APP_DIR="${IPGW_UI_APP_DIR:-$HOME/Applications}"
UNINSTALL=0
PURGE_UI_DATA=0
INSTALLED_BIN=0
LAUNCH="auto"

usage() {
  cat <<'EOF'
IPGW-Meta GUI / WebUI Installer & Uninstaller (macOS & Linux)

Usage:
  install-ui.sh [--component gui|web|all] [--version ui-vX.Y.Z[-beta.N]]
                [--bin-dir DIR] [--app-dir DIR] [--launch|--no-launch]
  install-ui.sh --uninstall [--component gui|web|all] [--purge-ui-data]

Options:
  --component      gui (default), web, or all
  --version        UI release tag (e.g. ui-v0.1.0-beta.3); defaults to latest ui-v* release
  --bin-dir        Directory for executables (default: ~/.local/bin)
  --app-dir        macOS Applications directory for IPGW-Meta.app (default: ~/Applications)
  --launch         Open the desktop client after installing, even if it was not running
  --no-launch      Never start or restart the desktop client
                   (default: restart it only if it was running in this desktop session)
  --uninstall      Uninstall installed GUI/WebUI binaries, shortcuts, and autostart entries
  --purge-ui-data  With --uninstall: also remove webui-state.json & logs (preserves config.yaml & keyring)
  --help           Show this help message
EOF
}

require_arg() {
  if (($# < 2)) || [[ -z "${2:-}" ]]; then
    echo "Option $1 requires a value" >&2
    exit 2
  fi
}

while (($# > 0)); do
  case "$1" in
    --component)
      require_arg "$@"
      COMPONENT="$2"
      shift 2
      ;;
    --version)
      require_arg "$@"
      VERSION="$2"
      shift 2
      ;;
    --bin-dir)
      require_arg "$@"
      BIN_DIR="$2"
      BIN_DIR_EXPLICIT=1
      shift 2
      ;;
    --app-dir)
      require_arg "$@"
      APP_DIR="$2"
      shift 2
      ;;
    --launch|--no-launch)
      mode=always
      if [[ "$1" == --no-launch ]]; then mode=never; fi
      if [[ "$LAUNCH" != auto && "$LAUNCH" != "$mode" ]]; then
        echo "--launch and --no-launch are mutually exclusive." >&2
        exit 2
      fi
      LAUNCH="$mode"
      shift
      ;;
    --uninstall)
      UNINSTALL=1
      shift
      ;;
    --purge-ui-data)
      PURGE_UI_DATA=1
      shift
      ;;
    --help|-h)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

case "$COMPONENT" in
  gui|web|all) ;;
  *)
    echo "Invalid --component '$COMPONENT' (expected: gui, web, or all)" >&2
    exit 2
    ;;
esac

if [[ "$LAUNCH" != auto && ( "$COMPONENT" == web || "$UNINSTALL" == 1 ) ]]; then
  echo "Launch options require a desktop installation." >&2
  exit 2
fi

OS_RAW="$(uname -s)"
ARCH_RAW="$(uname -m)"
case "$OS_RAW" in
  Darwin) GOOS="darwin" ;;
  Linux)  GOOS="linux" ;;
  *)
    echo "Unsupported OS: $OS_RAW" >&2
    exit 2
    ;;
esac

run_privileged() {
  if [[ "${EUID:-$(id -u)}" -eq 0 ]]; then
    "$@"
  elif command -v sudo >/dev/null 2>&1; then
    sudo "$@"
  else
    echo "Root privileges (or sudo) are required to run: $*" >&2
    echo "Re-run as root, install sudo, or pass --bin-dir ~/.local/bin to use the user-level tarball." >&2
    exit 1
  fi
}

if ((UNINSTALL == 1)); then
  echo "Uninstalling IPGW-Meta UI (component: ${COMPONENT})..."
  if [[ "$COMPONENT" == "gui" || "$COMPONENT" == "all" ]]; then
    pkill -x ipgw-gui >/dev/null 2>&1 || true
    if [[ "$GOOS" == "darwin" ]]; then
      rm -rf "${APP_DIR}/IPGW-Meta.app"
      rm -f "$HOME/Library/LaunchAgents/io.github.unbalancedcat.ipgw-meta.plist"
      echo "Removed ${APP_DIR}/IPGW-Meta.app and LaunchAgent."
    else
      DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
      CFG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}"
      if command -v dpkg >/dev/null 2>&1 && dpkg -s ipgw-gui >/dev/null 2>&1; then
        run_privileged env DEBIAN_FRONTEND=noninteractive apt-get remove -y ipgw-gui
        echo "Removed ipgw-gui Debian package."
      fi
      rm -f "${BIN_DIR}/ipgw-gui" "${BIN_DIR}/ipgw-gui.old"
      rm -f "${DATA_HOME}/applications/ipgw-meta.desktop"
      rm -f "${DATA_HOME}/icons/hicolor/256x256/apps/ipgw-meta.png"
      rm -f "${CFG_HOME}/autostart/ipgw-meta.desktop"
      if command -v update-desktop-database >/dev/null 2>&1; then
        update-desktop-database "${DATA_HOME}/applications" >/dev/null 2>&1 || true
      fi
      echo "Removed user-level ipgw-gui files, desktop entry, icon, and autostart."
    fi
  fi
  if [[ "$COMPONENT" == "web" || "$COMPONENT" == "all" ]]; then
    pkill -x ipgw-web >/dev/null 2>&1 || true
    rm -f "${BIN_DIR}/ipgw-web" "${BIN_DIR}/ipgw-web.old"
    echo "Removed ${BIN_DIR}/ipgw-web."
  fi
  if ((PURGE_UI_DATA == 1)); then
    if [[ "$GOOS" == "darwin" ]]; then
      CFG_DIR="$HOME/Library/Application Support/ipgw-meta"
    else
      CFG_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/ipgw-meta"
    fi
    rm -f "${CFG_DIR}/webui-state.json"
    rm -rf "${CFG_DIR}/logs"
    echo "Purged webui-state.json and logs (shared config.yaml & system keyring preserved)."
  else
    echo "Preserved user configuration (config.yaml, webui-state.json, logs, and system keyring)."
  fi
  echo "IPGW-Meta UI uninstall complete."
  exit 0
fi

for cmd in curl tar; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Required command not found: $cmd" >&2
    exit 2
  fi
done

case "$ARCH_RAW" in
  x86_64|amd64)  GOARCH="amd64" ;;
  arm64|aarch64) GOARCH="arm64" ;;
  *)
    echo "Unsupported architecture: $ARCH_RAW" >&2
    exit 2
    ;;
esac

if [[ -z "$VERSION" ]]; then
  echo "Resolving latest IPGW-Meta UI release (ui-v*)..."
  RELEASES_JSON="$(curl -fsSL --proto '=https' --tlsv1.2 \
    -H "Accept: application/vnd.github+json" \
    "https://api.github.com/repos/${REPO}/releases?per_page=30")"
  # Avoid `head -n 1` closing the pipe early under `set -o pipefail` (SIGPIPE 141 on large JSON).
  VERSION="$(printf '%s\n' "$RELEASES_JSON" | grep -Eo '"tag_name"[[:space:]]*:[[:space:]]*"ui-v[^"]+"' | sed -E 's/.*"([^"]+)"/\1/' | sed -n '1p' || true)"
  if [[ -z "$VERSION" ]]; then
    echo "Failed to resolve latest ui-v* release. Pass --version explicitly." >&2
    exit 1
  fi
fi

if [[ ! "$VERSION" =~ ^ui-v[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.]+)?$ ]]; then
  echo "Invalid UI release tag: $VERSION (expected ui-vX.Y.Z)" >&2
  exit 2
fi

BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
TMP_DIR="$(mktemp -d 2>/dev/null || mktemp -d -t ipgw-ui)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "Downloading SHA256SUMS for ${VERSION}..."
curl -fsSL --proto '=https' --tlsv1.2 "${BASE_URL}/SHA256SUMS" -o "${TMP_DIR}/SHA256SUMS"

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    echo "Neither sha256sum nor shasum found" >&2
    exit 2
  fi
}

has_checksum_asset() {
  local archive="$1"
  [[ -n "$(awk -v f="$archive" '$2 == f || $2 == "*" f {print $1; exit}' "${TMP_DIR}/SHA256SUMS")" ]]
}

download_and_verify() {
  local archive="$1"
  local dest="${TMP_DIR}/${archive}"
  local expected
  expected="$(awk -v f="$archive" '$2 == f || $2 == "*" f {print $1; exit}' "${TMP_DIR}/SHA256SUMS")"
  if [[ -z "$expected" ]]; then
    echo "Archive '${archive}' not found in SHA256SUMS for ${VERSION}" >&2
    exit 1
  fi
  echo "Downloading ${archive}..."
  curl -fL --proto '=https' --tlsv1.2 --progress-bar "${BASE_URL}/${archive}" -o "$dest"
  local actual
  actual="$(sha256_file "$dest")"
  if [[ "$actual" != "$expected" ]]; then
    echo "SHA256 mismatch for ${archive}: expected ${expected}, got ${actual}" >&2
    exit 1
  fi
  echo "Verified SHA256 for ${archive}."
}

# Record a single desktop client, never a list of processes to terminate.
GUI_PID=
GUI_ID=
GUI_DIR=
GUI_ARGS=()
GUI_ENV=()
GUI_TARGETS=()
GUI_MAC_PIDS=
GUI_PREVIOUS=
GUI_WINDOW=--show
GUI_BLOCKED=0

manual_restart() {
  GUI_BLOCKED=1
  echo "IPGW-Meta may still be running the previous version. Please restart it manually in its desktop session." >&2
}

# Return the PID start time used by the desktop's tray-only hint. Linux comm
# may contain spaces and ')' so count from the final closing parenthesis.
gui_start() {
  if [[ "$GOOS" == darwin ]]; then
    LC_ALL=C ps -p "$1" -o lstart= | sed 's/^ *//;s/ *$//'
  else
    local line
    line="$(cat "/proc/$1/stat")" || return 1
    awk '{print $20}' <<< "${line##*) }"
  fi
}

gui_identity() {
  local pid="$1" start key
  start="$(gui_start "$pid")" && [[ -n "$start" ]] || return 1
  if [[ "$GOOS" == darwin ]]; then
    local exe="$GUI_PROGRAM"
    if [[ "$pid" == "$GUI_PID" && -n "$GUI_PREVIOUS" ]]; then exe="$GUI_PREVIOUS"; fi
    # The bundle can move during replacement. Match its mapped executable,
    # not just the name printed by ps or a previous process with this PID.
    [[ "$(lsof -nP -a -p "$pid" -d txt -t "$exe" 2>/dev/null)" == "$pid" ]] || return 1
    key="$(stat -f '%d:%i' "$exe")" || return 1
  else
    key="$(stat -Lc '%d:%i' "/proc/$pid/exe")" || return 1
  fi
  [[ -n "$key" ]] && printf '%s:%s' "$start" "$key"
}

desktop_session() {
  [[ "$EUID" != 0 && -z "${SSH_CONNECTION:-}${SSH_TTY:-}${SSH_CLIENT:-}" ]] || return 1
  if [[ "$GOOS" == darwin ]]; then
    [[ "$(launchctl managername 2>/dev/null)" == Aqua ]] || return 1
    # Ask the calling user's graphical workspace, not the global process list.
    GUI_MAC_PIDS="$(osascript -l JavaScript -e 'ObjC.import("AppKit");
      var apps = $.NSWorkspace.sharedWorkspace.runningApplications, pids = [];
      for (var i = 0; i < apps.count; ++i) pids.push(apps.objectAtIndex(i).processIdentifier);
      pids.join("\n")' 2>/dev/null)" || return 1
  else
    [[ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]] || return 1
  fi
}

# Return 1 for a different session, 2 if we cannot safely tell.
gui_session() {
  local pid="$1" env_file="/proc/$1/environ"
  if [[ "$GOOS" == darwin ]]; then
    grep -Fxq "$pid" <<< "$GUI_MAC_PIDS" || return 2
    return 0
  fi
  [[ -r "$env_file" ]] || return 2
  if [[ -n "${XDG_SESSION_ID:-}" ]] && grep -zq '^XDG_SESSION_ID=' "$env_file"; then
    grep -Fzxq "XDG_SESSION_ID=$XDG_SESSION_ID" "$env_file" || return 1
  fi
  if [[ -n "${WAYLAND_DISPLAY:-}" ]]; then
    grep -zq '^WAYLAND_DISPLAY=.' "$env_file" || return 2
    grep -Fzxq "WAYLAND_DISPLAY=$WAYLAND_DISPLAY" "$env_file" || return 1
    if [[ -n "${XDG_RUNTIME_DIR:-}" ]]; then
      grep -Fzxq "XDG_RUNTIME_DIR=$XDG_RUNTIME_DIR" "$env_file" || return 2
    fi
  else
    grep -zq '^WAYLAND_DISPLAY=.' "$env_file" && return 1
    grep -zq '^DISPLAY=.' "$env_file" || return 2
    grep -Fzxq "DISPLAY=$DISPLAY" "$env_file" || return 1
  fi
  return 0
}

# Include the already identified process across an atomic replacement. Reject
# ambiguous matches and any change of identity before sending a signal.
find_gui() {
  local pid path target pids matches
  FOUND_PID=
  FOUND_ID=
  pids="$(pgrep -u "$EUID" -x ipgw-gui)" || [[ $? == 1 ]] || return 1
  for pid in $pids; do
    [[ "$pid" =~ ^[1-9][0-9]*$ ]] || return 1
    if [[ "$GOOS" == darwin ]]; then
      path="$(ps -ww -p "$pid" -o comm=)" || return 1
    else
      path="$(readlink "/proc/$pid/exe")" || return 1
      path="${path% (deleted)}"
    fi
    matches=0
    for target in "${GUI_TARGETS[@]}"; do
      if [[ "$target" == "$path" || "$target" -ef "$path" ]]; then matches=1; break; fi
    done
    if [[ "$matches" == 0 && "$pid" != "$GUI_PID" ]]; then continue; fi
    if gui_session "$pid"; then
      [[ -z "$FOUND_PID" ]] || return 1
      if [[ "$GOOS" == linux && "$pid" != "$GUI_PID" && ! "/proc/$pid/exe" -ef "$target" ]]; then
        return 1
      fi
      FOUND_ID="$(gui_identity "$pid" 2>/dev/null)" || return 1
      FOUND_PID="$pid"
    elif [[ $? != 1 ]]; then
      return 1
    fi
  done
}

# Do not copy the old process environment. Keep only the client's launch
# settings and the user's config location. Never evaluate argument text.
read_gui_options() {
  local pid="$1" entry rest arg next=skip
  local -a args
  args=()
  if [[ "$GOOS" == darwin ]]; then
    # ps cannot unambiguously reconstruct arbitrary argv. Only accept the
    # default launch, LaunchServices metadata and simple boolean switches.
    rest="$(ps -ww -p "$pid" -o command=)" || return 1
    [[ "$rest" == "$GUI_PROGRAM" || "$rest" == "$GUI_PROGRAM "* ]] || return 1
    # Detect an environment override without printing or retaining ps's
    # environment output. LaunchServices cannot replay the old working dir.
    LC_ALL=C ps eww -p "$pid" -o command= | awk '
      /(^| )IPGW_CONFIG=./ { custom=1 }
      /(^| )HOME=\// { known=1 }
      END { exit (custom || !known) }
    ' || return 1
    rest="${rest#"$GUI_PROGRAM"}"
    read -r -a args <<< "$rest"
    next=
  else
    GUI_DIR="$(readlink "/proc/$pid/cwd")" && [[ -d "$GUI_DIR" && -x "$GUI_DIR" ]] || return 1
    [[ -r "/proc/$pid/cmdline" && -r "/proc/$pid/environ" ]] || return 1
    while IFS= read -r -d '' entry; do
      case "$entry" in
        IPGW_CONFIG=*|XDG_CONFIG_HOME=*) GUI_ENV+=("$entry") ;;
      esac
    done < "/proc/$pid/environ" || return 1
    while IFS= read -r -d '' arg; do
      args+=("$arg")
    done < "/proc/$pid/cmdline" || return 1
    ((${#args[@]})) || return 1
  fi
  for arg in ${args[@]+"${args[@]}"}; do
    if [[ -n "$next" ]]; then
      if [[ "$next" == config ]]; then GUI_ARGS+=("$arg"); fi
      next=
      continue
    fi
    case "$arg" in
      -show|--show|-show=*|--show=*|-minimized|--minimized|-minimized=*|--minimized=*|-psn_*) ;;
      -wait-pid|--wait-pid) next=skip ;;
      -wait-pid=*|--wait-pid=*) ;;
      -keepalive|--keepalive|-keepalive=*|--keepalive=*) GUI_ARGS+=("$arg") ;;
      -config|--config|-config=*|--config=*)
        [[ "$GOOS" == linux ]] || return 1
        GUI_ARGS+=("$arg")
        if [[ "$arg" != *=* ]]; then next=config; fi ;;
      *) return 1 ;;
    esac
  done
  [[ -z "$next" ]]
}

# A private, per-launch hint is useful even on Wayland and macOS. Older X11
# builds can be identified by the window manager. Unknown means visible.
gui_window_mode() {
  local pid="$1" cache="${XDG_CACHE_HOME:-$HOME/.cache}" dir file start parent mode dmode fmode
  local clients id prop
  GUI_WINDOW=--show
  if [[ "$GOOS" == darwin ]]; then cache="$HOME/Library/Caches"; fi
  dir="$cache/ipgw-meta/upgrade"
  file="$dir/tray-$pid"
  if [[ -e "$file" || -L "$file" ]]; then
    [[ "$cache" == /* && ! -L "$cache" && ! -L "$cache/ipgw-meta" &&
       -d "$dir" && ! -L "$dir" && -O "$dir" && -f "$file" && ! -L "$file" && -O "$file" ]] || return 0
    for parent in "$cache" "$cache/ipgw-meta"; do
      [[ -d "$parent" && -O "$parent" ]] || return 0
      if [[ "$GOOS" == darwin ]]; then
        mode="$(stat -f %Lp "$parent")" || return 0
      else
        mode="$(stat -c %a "$parent")" || return 0
      fi
      (( (8#$mode & 0022) == 0 )) || return 0
    done
    if [[ "$GOOS" == darwin ]]; then
      dmode="$(stat -f %Lp "$dir")" || return 0
      fmode="$(stat -f '%Lp:%l' "$file")" || return 0
    else
      dmode="$(stat -c %a "$dir")" || return 0
      fmode="$(stat -c '%a:%h' "$file")" || return 0
    fi
    [[ "$dmode:$fmode" == 700:600:1 ]] || return 0
    start="$(gui_start "$pid")" || return 0
    if [[ -n "$start" ]] && cmp -s "$file" <(printf '%s\n' "$start"); then GUI_WINDOW=--minimized; fi
    return 0
  fi
  [[ "$GOOS" == linux && -z "${WAYLAND_DISPLAY:-}" && -n "${DISPLAY:-}" ]] || return 0
  command -v xprop >/dev/null 2>&1 || return 0
  clients="$(xprop -display "$DISPLAY" -root _NET_CLIENT_LIST 2>/dev/null)" || return 0
  [[ "$clients" == "_NET_CLIENT_LIST(WINDOW)"* ]] || return 0
  for id in $(printf '%s\n' "$clients" | grep -Eo '0x[0-9a-fA-F]+' || true); do
    prop="$(xprop -display "$DISPLAY" -id "$id" _NET_WM_PID 2>/dev/null)" || return 0
    [[ "$prop" =~ ^_NET_WM_PID\(CARDINAL\)[[:space:]]=[[:space:]][0-9]+$ ]] || return 0
    if [[ "$prop" == *" = $pid" ]]; then return 0; fi
  done
  GUI_WINDOW=--minimized
}

remember_gui() {
  GUI_PROGRAM="$1"
  GUI_TARGETS=("$@")
  GUI_BLOCKED=1
  if [[ "$LAUNCH" == never ]] || ! desktop_session || ! find_gui; then return 0; fi
  GUI_PID="$FOUND_PID"
  if [[ -n "$GUI_PID" ]]; then
    GUI_ID="$FOUND_ID"
    read_gui_options "$GUI_PID" || return 0
  fi
  GUI_BLOCKED=0
}

start_gui() {
  local i
  if [[ "$GOOS" == darwin ]]; then
    open -n "$APP_DIR/IPGW-Meta.app" --args ${GUI_WINDOW:+"$GUI_WINDOW"} ${GUI_ARGS[@]+"${GUI_ARGS[@]}"} || return 1
  else
    (
      if [[ -n "$GUI_DIR" ]]; then
        cd -- "$GUI_DIR" || exit 1
        unset IPGW_CONFIG XDG_CONFIG_HOME
        if ((${#GUI_ENV[@]})); then export "${GUI_ENV[@]}"; fi
      fi
      local -a cmd
      cmd=("$GUI_PROGRAM" ${GUI_WINDOW:+"$GUI_WINDOW"} ${GUI_ARGS[@]+"${GUI_ARGS[@]}"})
      if [[ "$session_cmd" == /* ]]; then cmd=("$session_cmd" "${cmd[@]}"); fi
      exec "$nohup_cmd" "${cmd[@]}"
    ) </dev/null >/dev/null 2>&1 &
  fi
  # A successful open(1) or an already running instance is not evidence that
  # the new program stayed up. Confirm the actual executable in this session.
  for ((i=0; i<25; i++)); do
    sleep 0.2
    if desktop_session && find_gui && [[ -n "$FOUND_PID" ]]; then
      if [[ "$GOOS" == linux && ! "/proc/$FOUND_PID/exe" -ef "$GUI_PROGRAM" ]]; then return 1; fi
      local started="$FOUND_PID" identity="$FOUND_ID"
      sleep 0.5
      desktop_session && find_gui && [[ "$FOUND_PID" == "$started" && "$FOUND_ID" == "$identity" ]] && return 0
    fi
  done
  return 1
}

restore_gui() {
  local i help_text nohup_cmd session_cmd
  if ((GUI_BLOCKED)); then manual_restart; return 0; fi
  if [[ -z "$GUI_PID" && "$LAUNCH" != always ]]; then return 0; fi
  if [[ ! -f "$GUI_PROGRAM" || ! -x "$GUI_PROGRAM" || -L "$GUI_PROGRAM" ]]; then
    manual_restart
    return 0
  fi
  if [[ -n "$GUI_PID" ]]; then gui_window_mode "$GUI_PID"; fi
  if [[ "$GOOS" == linux ]]; then
    nohup_cmd="$(type -P nohup || true)"
    session_cmd="$(type -P setsid || true)"
    [[ "$nohup_cmd" == /* ]] || { manual_restart; return 0; }
  fi
  help_text="$("$GUI_PROGRAM" --help </dev/null 2>&1)" || { manual_restart; return 0; }
  if [[ "$help_text" != *"-${GUI_WINDOW#--}"* ]]; then GUI_WINDOW=; fi
  if ! desktop_session || ! find_gui || [[ "$FOUND_PID" != "$GUI_PID" ]]; then
    manual_restart
    return 0
  fi
  if [[ -n "$GUI_PID" ]]; then
    if [[ "$FOUND_ID" != "$GUI_ID" ]] ||
       [[ -n "$GUI_DIR" && ( ! -x "$GUI_DIR" || ! "$GUI_DIR" -ef "/proc/$GUI_PID/cwd" ) ]] ||
       [[ ! -x "$GUI_PROGRAM" || -L "$GUI_PROGRAM" ]] ||
       [[ "$(gui_identity "$GUI_PID" 2>/dev/null)" != "$GUI_ID" ]] ||
       ! kill -TERM "$GUI_PID" 2>/dev/null; then
      manual_restart
      return 0
    fi
    for ((i=0; i<50; i++)); do
      if ! kill -0 "$GUI_PID" 2>/dev/null; then break; fi
      sleep 0.2
    done
    if ((i == 50)); then manual_restart; return 0; fi
  fi
  GUI_PID=
  if desktop_session && find_gui && [[ -z "$FOUND_PID" ]] && start_gui; then
    echo "Started IPGW-Meta ${VERSION}."
  else
    GUI_BLOCKED=1
    echo "IPGW-Meta was installed but restart could not be confirmed. Check the desktop before opening it manually." >&2
  fi
}

# A Desktop Action can mention this client while the main launcher belongs to
# another program. Only migrate the simple, single-command entries we write.
simple_gui_entry() {
  GUI_LEGACY_PATH="$1" awk '
    BEGIN { old = ENVIRON["GUI_LEGACY_PATH"] }
    /^\[/ { if ($0 != "[Desktop Entry]" || seen++) custom = 1 }
    /^Exec[[:space:]]*=/ {
      commands++
      if ($0 != "Exec=" old && $0 != "Exec=\"" old "\"") custom = 1
    }
    END { exit (custom || commands != 1) }
  ' "$2"
}

# APT may have waited for authorization. Even when we did not request a
# restart, a new or different session can now be using the user installation.
can_retire_legacy_gui() {
  local legacy="$1" autostart="$2" pids pid path
  if [[ -e "$autostart" || -L "$autostart" ]]; then
    [[ -f "$autostart" && ! -L "$autostart" && -O "$autostart" && -r "$autostart" ]] || return 1
    # Leave custom command lines pointing to the old install intact.
    if grep -Fq -- "$legacy" "$autostart" &&
       ! simple_gui_entry "$legacy" "$autostart"; then
      return 1
    fi
  fi
  pids="$(pgrep -u "$EUID" -x ipgw-gui)" || [[ $? == 1 ]] || return 1
  for pid in $pids; do
    [[ "$pid" =~ ^[1-9][0-9]*$ ]] || return 1
    path="$(readlink "/proc/$pid/exe")" || return 1
    if [[ "${path% (deleted)}" == "$legacy" || "/proc/$pid/exe" -ef "$legacy" ]]; then
      return 1
    fi
  done
  return 0
}

# Desktop Entry string escaping is decoded before Exec quoting. Keep the
# executable a single argument, even for spaces or shell metacharacters.
linux_gui_command() {
  local dir="$1" arg="$1/ipgw-gui" prefix= suffix=
  # GIO checks the executable before expanding %% and the desktop spec
  # forbids '=' in its name. Pass these directories as data to GNU env.
  if [[ "$dir" == *[%=]* ]]; then
    prefix='/usr/bin/env -C '
    arg="$dir"
    suffix=' "./ipgw-gui"'
  fi
  arg=${arg//\\/\\\\}
  arg=${arg//\"/\\\"}
  arg=${arg//\$/\\\$}
  arg=${arg//\`/\\\`}
  arg=${arg//\\/\\\\}
  arg=${arg//%/%%}
  arg=${arg//$'\t'/\\t}
  arg=${arg//$'\r'/\\r}
  arg=${arg//$'\n'/\\n}
  printf '%s"%s"%s' "$prefix" "$arg" "$suffix"
}

install_gui() {
  if [[ "$GOOS" == "darwin" ]]; then
    if [[ "$GOARCH" != "arm64" ]]; then
      echo "macOS Desktop GUI prebuilt package currently targets arm64 (Apple Silicon)." >&2
      exit 1
    fi
    if ! command -v unzip >/dev/null 2>&1; then
      echo "unzip is required on macOS" >&2
      exit 2
    fi
    local archive="ipgw-gui-darwin-arm64.zip"
    download_and_verify "$archive"
    mkdir -p "$TMP_DIR/gui" "$APP_DIR"
    APP_DIR="$(cd -- "$APP_DIR" && pwd -P)"
    unzip -qo "${TMP_DIR}/${archive}" -d "$TMP_DIR/gui"
    local app="$APP_DIR/IPGW-Meta.app" stage new_id
    [[ -x "$TMP_DIR/gui/IPGW-Meta.app/Contents/MacOS/ipgw-gui" ]] || { echo "Invalid GUI archive." >&2; return 1; }
    stage="$(mktemp -d "$APP_DIR/.ipgw-upgrade.XXXXXXXX")"
    mv "$TMP_DIR/gui/IPGW-Meta.app" "$stage/new.app"
    new_id="$(stat -f '%d:%i' "$stage/new.app/Contents/MacOS/ipgw-gui")"
    remember_gui "$app/Contents/MacOS/ipgw-gui"
    if [[ -e "$app" ]]; then
      mv "$app" "$stage/previous.app"
      GUI_PREVIOUS="$stage/previous.app/Contents/MacOS/ipgw-gui"
      GUI_TARGETS+=("$GUI_PREVIOUS")
    fi
    if [[ -e "$app" || -L "$app" ]] || ! mv "$stage/new.app" "$app"; then
      if [[ -e "$app" || -L "$app" ]]; then
        echo "Another application appeared during installation. Check $stage." >&2
      elif [[ -e "$stage/previous.app" ]] && ! mv "$stage/previous.app" "$app"; then
        echo "Could not restore the previous app. Recovery files are in $stage." >&2
      else
        echo "Application replacement failed. Check $stage." >&2
      fi
      return 1
    fi
    if [[ "$(stat -f '%d:%i' "$GUI_PROGRAM" 2>/dev/null)" != "$new_id" ]]; then
      echo "Could not verify the replacement app. Recovery files are in $stage." >&2
      return 1
    fi
    if command -v xattr >/dev/null 2>&1; then
      xattr -dr com.apple.quarantine "$app" >/dev/null 2>&1 || true
    fi
    echo "Installed IPGW-Meta.app to $app"
    restore_gui
    rm -rf "$stage/previous.app"
    rmdir "$stage"
    echo "Launch with: open \"$app\""
  else
    if [[ "$GOARCH" != "amd64" ]]; then
      echo "Linux Desktop GUI prebuilt package currently targets amd64." >&2
      exit 1
    fi
    local data_home="${XDG_DATA_HOME:-$HOME/.local/share}"
    local cfg_home="${XDG_CONFIG_HOME:-$HOME/.config}"
    local deb_archive="ipgw-gui-linux-amd64.deb"

    if command -v dpkg >/dev/null 2>&1 && command -v apt-get >/dev/null 2>&1 && \
       ((BIN_DIR_EXPLICIT == 0)) && has_checksum_asset "$deb_archive"; then
      download_and_verify "$deb_archive"
      local expected_version legacy="$BIN_DIR/ipgw-gui" entry="$data_home/applications/ipgw-meta.desktop"
      local legacy_id= entry_id= autostart_file="$cfg_home/autostart/ipgw-meta.desktop"
      expected_version="$(dpkg-deb -f "$TMP_DIR/$deb_archive" Version)"
      [[ -n "$expected_version" ]] || return 1

      # A matching desktop entry identifies an earlier user install. Do not
      # remove arbitrary same-named executables or redirect unrelated entries.
      if [[ -f "$legacy" && ! -L "$legacy" && -O "$legacy" &&
            -f "$entry" && ! -L "$entry" && -O "$entry" ]] &&
         simple_gui_entry "$legacy" "$entry"; then
        legacy_id="$(stat -c '%d:%i' "$legacy")"
        entry_id="$(stat -c '%d:%i' "$entry")"
        remember_gui /usr/bin/ipgw-gui "$legacy"
      else
        remember_gui /usr/bin/ipgw-gui
      fi
      echo "Installing ${deb_archive} via apt-get (includes runtime dependencies & AppArmor profile)..."
      run_privileged env DEBIAN_FRONTEND=noninteractive apt-get install -y "${TMP_DIR}/${deb_archive}"
      if [[ "$(dpkg-query -W -f='${Status}' ipgw-gui)" != "install ok installed" ||
            "$(dpkg-query -W -f='${Version}' ipgw-gui)" != "$expected_version" ||
            ! -f /usr/bin/ipgw-gui || ! -x /usr/bin/ipgw-gui ]]; then
        echo "Could not verify the installed ipgw-gui package. Check it manually." >&2
        return 1
      fi
      restore_gui
      if [[ "$GUI_BLOCKED" == 0 && -n "$legacy_id" && "$(stat -c '%d:%i' "$legacy" 2>/dev/null)" == "$legacy_id" &&
            "$(stat -c '%d:%i' "$entry" 2>/dev/null)" == "$entry_id" ]] &&
         simple_gui_entry "$legacy" "$entry" &&
         can_retire_legacy_gui "$legacy" "$autostart_file"; then
        if [[ -f "$autostart_file" && ! -L "$autostart_file" && -O "$autostart_file" ]] &&
           simple_gui_entry "$legacy" "$autostart_file"; then
          awk '/^Exec=/ {$0="Exec=\"/usr/bin/ipgw-gui\""} {print}' \
            "$autostart_file" > "$TMP_DIR/autostart.desktop"
          install -m 0644 "$TMP_DIR/autostart.desktop" "$autostart_file"
        fi
        rm -f "$legacy" "$entry"
        if command -v update-desktop-database >/dev/null 2>&1; then
          update-desktop-database "$data_home/applications" >/dev/null 2>&1 || true
        fi
      elif [[ -n "$legacy_id" ]]; then
        echo "Kept the previous user installation. Check the desktop and autostart entries before removing it." >&2
      fi
      echo "Installed ipgw-gui package to /usr/bin/ipgw-gui (with desktop entry, icon & AppArmor profile)."
    else
      local archive="ipgw-gui-linux-amd64.tar.gz"
      download_and_verify "$archive"
      mkdir -p "$TMP_DIR/gui" "$BIN_DIR" \
        "${data_home}/applications" \
        "${data_home}/icons/hicolor/256x256/apps"
      tar -xzf "${TMP_DIR}/${archive}" -C "$TMP_DIR/gui"
      # Preserve trailing newlines in a directory name across substitution.
      BIN_DIR="$(CDPATH= cd -P -- "$BIN_DIR" && printf '%s/' "$PWD")"
      BIN_DIR="${BIN_DIR%/}"
      local staged_gui
      staged_gui="$(mktemp "$BIN_DIR/.ipgw-gui.XXXXXXXX")"
      if ! install -m 0755 "$TMP_DIR/gui/ipgw-gui" "$staged_gui"; then
        rm -f "$staged_gui"
        return 1
      fi
      remember_gui "$BIN_DIR/ipgw-gui"
      if ! mv -fT "$staged_gui" "$BIN_DIR/ipgw-gui"; then
        rm -f "$staged_gui"
        return 1
      fi
      if [[ -f "$TMP_DIR/gui/ipgw-meta.png" ]]; then
        install -m 0644 "$TMP_DIR/gui/ipgw-meta.png" "${data_home}/icons/hicolor/256x256/apps/ipgw-meta.png"
      fi
      if [[ -f "$TMP_DIR/gui/ipgw-meta.desktop" ]]; then
        # ENVIRON avoids interpreting the escaped path a second time in awk -v.
        tr -d '\r' < "$TMP_DIR/gui/ipgw-meta.desktop" \
          | GUI_EXEC="$(linux_gui_command "$BIN_DIR")" awk '/^Exec=/{print "Exec=" ENVIRON["GUI_EXEC"]; next} {print}' \
          > "${data_home}/applications/ipgw-meta.desktop"
        chmod 0644 "${data_home}/applications/ipgw-meta.desktop"
      fi
      if command -v update-desktop-database >/dev/null 2>&1; then
        update-desktop-database "${data_home}/applications" >/dev/null 2>&1 || true
      fi
      if command -v gtk-update-icon-cache >/dev/null 2>&1; then
        gtk-update-icon-cache -f -t "${data_home}/icons/hicolor" >/dev/null 2>&1 || true
      fi
      restore_gui
      INSTALLED_BIN=1
      echo "Installed ipgw-gui to ${BIN_DIR}/ipgw-gui (with desktop entry & icon)"
      if [[ -r /proc/sys/kernel/apparmor_restrict_unprivileged_userns ]] && \
         [[ "$(cat /proc/sys/kernel/apparmor_restrict_unprivileged_userns 2>/dev/null || true)" == "1" ]]; then
        echo ""
        echo "Warning: AppArmor unprivileged userns restriction is enabled on this system (Ubuntu 24.04+)." >&2
        echo "User-level binaries under ${BIN_DIR} may fail to start WebKitGTK's bwrap sandbox." >&2
        echo "Re-run install-ui.sh without --bin-dir to install the .deb package with an AppArmor profile." >&2
      fi
    fi
  fi
}

install_web() {
  local archive="ipgw-web-${GOOS}-${GOARCH}.tar.gz"
  download_and_verify "$archive"
  mkdir -p "$TMP_DIR/web" "$BIN_DIR"
  tar -xzf "${TMP_DIR}/${archive}" -C "$TMP_DIR/web"
  install -m 0755 "$TMP_DIR/web/ipgw-web" "${BIN_DIR}/ipgw-web"
  echo "Installed ipgw-web to ${BIN_DIR}/ipgw-web"
}

if [[ "$COMPONENT" == "gui" || "$COMPONENT" == "all" ]]; then
  install_gui
fi
if [[ "$COMPONENT" == "web" || "$COMPONENT" == "all" ]]; then
  install_web
  INSTALLED_BIN=1
fi

if ((INSTALLED_BIN == 1)); then
  case ":${PATH}:" in
    *":${BIN_DIR}:"*) ;;
    *)
      echo ""
      echo "Tip: add ${BIN_DIR} to your PATH to run installed commands directly:"
      echo "  export PATH=\"${BIN_DIR}:\$PATH\""
      ;;
  esac
fi
