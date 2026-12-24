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

usage() {
  cat <<'EOF'
IPGW-Meta GUI / WebUI Installer & Uninstaller (macOS & Linux)

Usage:
  install-ui.sh [--component gui|web|all] [--version ui-vX.Y.Z[-beta.N]]
                [--bin-dir DIR] [--app-dir DIR]
  install-ui.sh --uninstall [--component gui|web|all] [--purge-ui-data]

Options:
  --component      gui (default), web, or all
  --version        UI release tag (e.g. ui-v0.1.0-beta.3); defaults to latest ui-v* release
  --bin-dir        Directory for executables (default: ~/.local/bin)
  --app-dir        macOS Applications directory for IPGW-Meta.app (default: ~/Applications)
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

# Snapshot only the matching desktop process. Never use the visibility hint
# to identify a process or to decide whether a GUI should be started.
gui_pid=
gui_identity=
gui_cache=

gui_session_matches() {
  local pid="$1"
  if [[ "$GOOS" == darwin ]]; then
    [[ "$(stat -f %u /dev/console)" == "$EUID" && "$(launchctl managername)" == Aqua ]]
  else
    local env_file="/proc/$pid/environ"
    [[ -r "$env_file" ]] || return 1
    if [[ -n "${XDG_SESSION_ID:-}" ]] && grep -zq "^XDG_SESSION_ID=" "$env_file"; then
      grep -Fzxq "XDG_SESSION_ID=$XDG_SESSION_ID" "$env_file" || return 1
    fi
    if [[ -n "${WAYLAND_DISPLAY:-}" ]]; then
      grep -Fzxq "WAYLAND_DISPLAY=$WAYLAND_DISPLAY" "$env_file"
    else
      [[ -n "${DISPLAY:-}" ]] && grep -Fzxq "DISPLAY=$DISPLAY" "$env_file"
    fi
  fi
}

gui_process_id() {
  local pid="$1"
  if [[ "$GOOS" == darwin ]]; then
    ps -p "$pid" -o uid=,lstart=,comm=
  else
    # Start ticks plus executable inode remain stable across atomic replacement.
    local ticks inode
    ticks="$(awk '{print $22}' "/proc/$pid/stat")" || return 1
    inode="$(stat -Lc '%d:%i' "/proc/$pid/exe")" || return 1
    printf '%s:%s' "$ticks" "$inode"
  fi
}

remember_gui() {
  gui_pid=
  [[ "$EUID" != 0 && -z "${SSH_CONNECTION:-}${SSH_TTY:-}" ]] || return 0
  local pid exe target
  gui_cache="${XDG_CACHE_HOME:-$HOME/.cache}"
  if [[ "$GOOS" == darwin ]]; then gui_cache="$HOME/Library/Caches"; fi
  while read -r pid; do
    [[ "$pid" =~ ^[1-9][0-9]*$ ]] || continue
    if [[ "$GOOS" == darwin ]]; then
      exe="$(ps -p "$pid" -o comm=)" || continue
    else
      exe="$(readlink "/proc/$pid/exe")" || continue
    fi
    for target in "$@"; do
      [[ -f "$target" && "$exe" -ef "$target" ]] || continue
      gui_session_matches "$pid" || continue
      if [[ -n "$gui_pid" ]]; then
        echo "Multiple matching GUI instances. Restart manually." >&2
        gui_pid=
        return 0
      fi
      gui_identity="$(gui_process_id "$pid")" || continue
      [[ -n "$gui_identity" ]] || continue
      gui_pid="$pid"
      break
    done
  done < <(pgrep -u "$EUID" -x ipgw-gui || true)
}

restore_gui() {
  [[ -n "$gui_pid" ]] || return 0
  local target="$1" mode=--show i
  if [[ ! -x "$target" || "$(gui_process_id "$gui_pid" 2>/dev/null)" != "$gui_identity" ]] ||
     ! gui_session_matches "$gui_pid"; then
    echo "GUI instance changed or target unavailable. Check the desktop manually." >&2
    return 0
  fi
  local marker="$gui_cache/ipgw-meta/tray-$gui_pid"
  if [[ -f "$marker" && ! -L "$marker" ]]; then mode=--minimized; fi
  if ! kill -TERM "$gui_pid"; then
    echo "Could not stop previous GUI. Restart manually." >&2
    return 0
  fi
  for ((i=0; i<100; i++)); do
    if ! kill -0 "$gui_pid" 2>/dev/null; then
      if [[ "$mode" == --minimized ]]; then rm -f "$marker" || true; fi
      if [[ "$GOOS" == darwin ]]; then
        open "$APP_DIR/IPGW-Meta.app" --args "$mode" || echo "Open IPGW-Meta.app manually." >&2
      else
        nohup "$target" "$mode" </dev/null >/dev/null 2>&1 &
        local child=$!
        sleep 0.3
        kill -0 "$child" 2>/dev/null || echo "Check the running GUI or launch $target manually." >&2
      fi
      return 0
    fi
    sleep 0.1
  done
  echo "Previous GUI is still exiting. Restart manually." >&2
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
    unzip -qo "${TMP_DIR}/${archive}" -d "$TMP_DIR/gui"
    local app="$APP_DIR/IPGW-Meta.app" stage
    [[ -x "$TMP_DIR/gui/IPGW-Meta.app/Contents/MacOS/ipgw-gui" ]] || return 1
    stage="$(mktemp -d "$APP_DIR/.ipgw-upgrade.XXXXXXXX")"
    mv "$TMP_DIR/gui/IPGW-Meta.app" "$stage/new.app"
    remember_gui "$app/Contents/MacOS/ipgw-gui"
    if [[ -e "$app" ]]; then mv "$app" "$stage/previous.app"; fi
    if ! mv "$stage/new.app" "$app"; then
      if [[ -e "$stage/previous.app" ]]; then mv "$stage/previous.app" "$app"; fi
      echo "Unable to replace application. Check $stage." >&2
      return 1
    fi
    if command -v xattr >/dev/null 2>&1; then
      xattr -dr com.apple.quarantine "${APP_DIR}/IPGW-Meta.app" >/dev/null 2>&1 || true
    fi
    restore_gui "$app/Contents/MacOS/ipgw-gui"
    rm -rf "$stage/previous.app"
    rmdir "$stage"
    echo "Installed IPGW-Meta.app to ${APP_DIR}/IPGW-Meta.app"
    echo "Launch with: open \"${APP_DIR}/IPGW-Meta.app\""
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
      remember_gui /usr/bin/ipgw-gui "$BIN_DIR/ipgw-gui"
      local expected_version
      expected_version="$(dpkg-deb -f "$TMP_DIR/$deb_archive" Version)"
      echo "Installing ${deb_archive} via apt-get (includes runtime dependencies & AppArmor profile)..."
      run_privileged env DEBIAN_FRONTEND=noninteractive apt-get install -y "${TMP_DIR}/${deb_archive}"

      if [[ "$(dpkg-query -W -f='${Version}' ipgw-gui)" != "$expected_version" || ! -x /usr/bin/ipgw-gui ]]; then
        echo "Installed package version could not be verified. Check ipgw-gui manually." >&2
        return 1
      fi
      restore_gui /usr/bin/ipgw-gui

      # Remove stale user-level install/desktop entry that would shadow /usr/share/applications/ipgw-meta.desktop.
      local cleaned_legacy=0
      if [[ -e "${BIN_DIR}/ipgw-gui" || -e "${BIN_DIR}/ipgw-gui.old" ]]; then
        rm -f "${BIN_DIR}/ipgw-gui" "${BIN_DIR}/ipgw-gui.old"
        cleaned_legacy=1
      fi
      if [[ -e "${data_home}/applications/ipgw-meta.desktop" ]]; then
        rm -f "${data_home}/applications/ipgw-meta.desktop"
        cleaned_legacy=1
      fi
      if [[ -e "${data_home}/icons/hicolor/256x256/apps/ipgw-meta.png" ]]; then
        rm -f "${data_home}/icons/hicolor/256x256/apps/ipgw-meta.png"
        cleaned_legacy=1
      fi
      if ((cleaned_legacy == 1)); then
        if command -v update-desktop-database >/dev/null 2>&1; then
          update-desktop-database "${data_home}/applications" >/dev/null 2>&1 || true
        fi
        if command -v gtk-update-icon-cache >/dev/null 2>&1; then
          gtk-update-icon-cache -f -t "${data_home}/icons/hicolor" >/dev/null 2>&1 || true
        fi
        echo "Cleaned up legacy user-level ipgw-gui files & desktop entry so the system package is used."
      fi

      local autostart_file="${cfg_home}/autostart/ipgw-meta.desktop"
      if [[ -f "$autostart_file" ]] && grep -Eq '^Exec=.*ipgw-gui' "$autostart_file" && \
         ! grep -Eq '^Exec="?/usr/bin/ipgw-gui"?([[:space:]]|$)' "$autostart_file"; then
        awk 'BEGIN{OFS="="} /^Exec=/{print "Exec", "\"/usr/bin/ipgw-gui\""; next} {print}' \
          "$autostart_file" > "${TMP_DIR}/autostart.desktop"
        install -m 0644 "${TMP_DIR}/autostart.desktop" "$autostart_file"
        echo "Updated autostart entry ${autostart_file} to launch /usr/bin/ipgw-gui."
      fi
      echo "Installed ipgw-gui package to /usr/bin/ipgw-gui (with desktop entry, icon & AppArmor profile)."
    else
      local archive="ipgw-gui-linux-amd64.tar.gz"
      download_and_verify "$archive"
      mkdir -p "$TMP_DIR/gui" "$BIN_DIR" \
        "${data_home}/applications" \
        "${data_home}/icons/hicolor/256x256/apps"
      tar -xzf "${TMP_DIR}/${archive}" -C "$TMP_DIR/gui"
      local staged_gui
      staged_gui="$(mktemp "$BIN_DIR/.ipgw-gui.XXXXXXXX")"
      install -m 0755 "$TMP_DIR/gui/ipgw-gui" "$staged_gui"
      remember_gui "$BIN_DIR/ipgw-gui"
      if ! mv -fT "$staged_gui" "$BIN_DIR/ipgw-gui"; then
        rm -f "$staged_gui"
        return 1
      fi
      restore_gui "$BIN_DIR/ipgw-gui"
      if [[ -f "$TMP_DIR/gui/ipgw-meta.png" ]]; then
        install -m 0644 "$TMP_DIR/gui/ipgw-meta.png" "${data_home}/icons/hicolor/256x256/apps/ipgw-meta.png"
      fi
      if [[ -f "$TMP_DIR/gui/ipgw-meta.desktop" ]]; then
        tr -d '\r' < "$TMP_DIR/gui/ipgw-meta.desktop" \
          | awk -v exec_bin="${BIN_DIR}/ipgw-gui" 'BEGIN{OFS="="} /^Exec=/{print "Exec", exec_bin; next} {print}' \
          > "${data_home}/applications/ipgw-meta.desktop"
        chmod 0644 "${data_home}/applications/ipgw-meta.desktop"
      fi
      if command -v update-desktop-database >/dev/null 2>&1; then
        update-desktop-database "${data_home}/applications" >/dev/null 2>&1 || true
      fi
      if command -v gtk-update-icon-cache >/dev/null 2>&1; then
        gtk-update-icon-cache -f -t "${data_home}/icons/hicolor" >/dev/null 2>&1 || true
      fi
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
