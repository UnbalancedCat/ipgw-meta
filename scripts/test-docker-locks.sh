#!/usr/bin/env bash
# Use a locally built image. Keep the real entrypoint but replace the server
# with a test binary; no account, real data volume or network is required.
set -euo pipefail
image="${1:?Pass a locally built ipgw-web image}"
arch="$(docker image inspect --format '{{.Architecture}}' "$image")"
tmp="$(mktemp -d)"
volume="$(docker volume create)"
trap 'rm -rf "$tmp"; docker volume rm "$volume" >/dev/null' EXIT
GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go test -c -o "$tmp/lock-test" ./internal/keepalive
chmod 755 "$tmp/lock-test"
check() {
  local expected="$1"
  shift
  docker run --rm --pull never --network none --no-healthcheck \
    -v "$volume:/data" -v "$tmp/lock-test:/usr/local/bin/ipgw-web:ro" \
    -e IPGW_TEST_IMAGE_CONFIG="$expected" "$@" "$image" \
    -test.run '^(TestDockerUserConfigLocks|TestProcessLock)$' -test.v
}
check /data/.config
check /data/.config
check /data/custom -e XDG_CONFIG_HOME=/data/custom
