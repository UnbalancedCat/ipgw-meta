#!/bin/sh
set -eu

PUID="${PUID:-1000}"
PGID="${PGID:-1000}"

is_positive_int() {
    case "$1" in
        ''|*[!0-9]*) return 1 ;;
        0) return 1 ;;
    esac
    # Reject leading zeros like 00
    [ "$1" -gt 0 ] 2>/dev/null
}

if [ "$(id -u)" -eq 0 ]; then
    if ! is_positive_int "$PUID" || ! is_positive_int "$PGID"; then
        echo "ipgw-web: invalid PUID ($PUID) or PGID ($PGID); must be positive integers (root UID/GID 0 is refused)" >&2
        exit 2
    fi

    DATA_DIR="/data"
    mkdir -p "$DATA_DIR"
    chown -R "${PUID}:${PGID}" "$DATA_DIR"
    chmod 700 "$DATA_DIR"

    if [ -d "${DATA_DIR}/secrets" ] && [ ! -L "${DATA_DIR}/secrets" ]; then
        chmod 700 "${DATA_DIR}/secrets"
        find "${DATA_DIR}/secrets" -maxdepth 1 -type f -exec chmod 600 {} +
    fi

    exec su-exec "${PUID}:${PGID}" /usr/local/bin/ipgw-web "$@"
fi

exec /usr/local/bin/ipgw-web "$@"
