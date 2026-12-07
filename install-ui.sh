#!/usr/bin/env bash
set -euo pipefail
umask 022

REPO="UnbalancedCat/ipgw-meta"
COMPONENT="gui"
VERSION="${IPGW_UI_VERSION:-}"
BIN_DIR="${IPGW_UI_BIN_DIR:-$HOME/.local/bin}"
APP_DIR="${IPGW_UI_APP_DIR:-$HOME/Applications}"
UNINSTALL=0
PURGE_UI_DATA=0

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
      rm -f "${BIN_DIR}/ipgw-gui" "${BIN_DIR}/ipgw-gui.old"
      rm -f "${DATA_HOME}/applications/ipgw-meta.desktop"
      rm -f "${DATA_HOME}/icons/hicolor/256x256/apps/ipgw-meta.png"
      rm -f "${CFG_HOME}/autostart/ipgw-meta.desktop"
      if command -v update-desktop-database >/dev/null 2>&1; then
        update-desktop-database "${DATA_HOME}/applications" >/dev/null 2>&1 || true
      fi
      echo "Removed ${BIN_DIR}/ipgw-gui, desktop entry, icon, and autostart."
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
    pkill -x ipgw-gui >/dev/null 2>&1 || true
    mkdir -p "$TMP_DIR/gui" "$APP_DIR"
    unzip -qo "${TMP_DIR}/${archive}" -d "$TMP_DIR/gui"
    rm -rf "${APP_DIR}/IPGW-Meta.app"
    mv "$TMP_DIR/gui/IPGW-Meta.app" "${APP_DIR}/IPGW-Meta.app"
    if command -v xattr >/dev/null 2>&1; then
      xattr -dr com.apple.quarantine "${APP_DIR}/IPGW-Meta.app" >/dev/null 2>&1 || true
    fi
    echo "Installed IPGW-Meta.app to ${APP_DIR}/IPGW-Meta.app"
    echo "Launch with: open \"${APP_DIR}/IPGW-Meta.app\""
  else
    if [[ "$GOARCH" != "amd64" ]]; then
      echo "Linux Desktop GUI prebuilt package currently targets amd64." >&2
      exit 1
    fi
    local archive="ipgw-gui-linux-amd64.tar.gz"
    local data_home="${XDG_DATA_HOME:-$HOME/.local/share}"
    download_and_verify "$archive"
    mkdir -p "$TMP_DIR/gui" "$BIN_DIR" \
      "${data_home}/applications" \
      "${data_home}/icons/hicolor/256x256/apps"
    tar -xzf "${TMP_DIR}/${archive}" -C "$TMP_DIR/gui"
    install -m 0755 "$TMP_DIR/gui/ipgw-gui" "${BIN_DIR}/ipgw-gui"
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
    echo "Installed ipgw-gui to ${BIN_DIR}/ipgw-gui (with desktop entry & icon)"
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

INSTALLED_BIN=0
if [[ "$COMPONENT" == "gui" || "$COMPONENT" == "all" ]]; then
  install_gui
  if [[ "$GOOS" == "linux" ]]; then
    INSTALLED_BIN=1
  fi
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
