#!/usr/bin/env bash
# Checks that the image's default non-root user can hold reconnect locks (#95).
# Runs without a network and without credentials: ipgw-web only listens on the
# container's loopback address, where no admin token is configured or required.
set -euo pipefail

image="${1:?usage: test-docker-keepalive.sh IMAGE}"
base=http://127.0.0.1:19234/api/v1
second=http://127.0.0.1:19235/api/v1

# IDs assigned by Docker, set only after this run created the resource, so
# cleanup never touches anything else.
container=""
volume=""

remove_container() {
  if [ -n "$container" ]; then
    docker rm --force "$container" >/dev/null
    container=""
  fi
}

cleanup() {
  remove_container || true
  if [ -n "$volume" ]; then docker volume rm "$volume" >/dev/null || true; fi
}
trap cleanup EXIT

# Report the container state only. Logs may hold more than a test should print.
fail() {
  echo "$1" >&2
  if [ -n "$container" ]; then
    docker inspect --format 'container: {{.State.Status}}, exit code {{.State.ExitCode}}' "$container" >&2 || true
  fi
  exit 1
}

api() {
  docker exec "$container" wget -T 3 -qO- "$@"
}

wait_ready() {
  for ((attempt = 0; attempt < 60; attempt++)); do
    if docker exec "$container" wget -T 1 -qO- "$1/health" >/dev/null 2>&1; then return; fi
    sleep 0.5
  done
  fail "ipgw-web did not become ready"
}

start() {
  container="$(docker create --network none --volume "$volume:/data" "$@" \
    "$image" --keepalive --listen 127.0.0.1:19234)"
  docker start "$container" >/dev/null || fail "the container did not start"
  wait_ready "$base"
  # docker exec defaults to root, so check the server's real and effective UIDs.
  docker exec "$container" awk '/^Uid:/ {ok = ($2 == 1000 && $3 == 1000)} END {exit !ok}' /proc/1/status ||
    fail "ipgw-web must use the default UID 1000"
  [ "$(docker exec "$container" printenv XDG_CONFIG_HOME)" = "$config_home" ] ||
    fail "the image must use $config_home as the configuration directory"
}

check_lock_dir() {
  local dir="$config_home/ipgw-meta-locks"
  [ "$(docker exec "$container" stat -c '%u:%a' "$dir")" = 1000:700 ] ||
    fail "the lock directory must be private to UID 1000 (0700)"
  docker exec "$container" sh -c 'test -f "$1/admission.lock"' sh "$dir" ||
    fail "the server did not create the admission lock in the expected directory"
}

add_rule() {
  api --header 'Content-Type: application/json' \
    --post-data "{\"id\":\"$2\",\"enabled\":true,\"bind_ip\":\"$3\",\"interval_seconds\":60}" \
    "$1/keepalive/rules" >/dev/null || fail "could not save rule $2"
}

expect() {
  local rules
  rules="$(api "$1/keepalive")" || fail "could not read the rules"
  jq -e "$2" <<< "$rules" >/dev/null || {
    jq -c '.data.rules[] | {id: .rule.id, state, lock_reason}' <<< "$rules" >&2
    fail "$3"
  }
}

two_exits='[.data.rules[] | select(.rule.bind_ip // "" | startswith("192.0.2."))]
  | length == 2 and all(.rule.enabled and (has("lock_reason") | not))'

check_competitor() {
  # A separate process with its own configuration still honors the same locks.
  docker exec --detach "$container" su-exec 1000:1000 env IPGW_CONFIG=/tmp/other/config.yaml \
    ipgw-web --keepalive --listen 127.0.0.1:19235
  wait_ready "$second"
  add_rule "$second" same 192.0.2.1
  expect "$second" '.data.rules[] | select(.rule.id == "same") | .lock_reason == "busy"' \
    "another process must not share an occupied exit"
  add_rule "$second" free 192.0.2.3
  expect "$second" '.data.rules[] | select(.rule.id == "free") | has("lock_reason") | not' \
    "another process must still get an unused exit"
}

check_volume() {
  local config_home=$1
  shift
  volume="$(docker volume create)"
  start "$@"
  # The built-in default-route rule overlaps every exit in other processes.
  api --header 'Content-Type: application/json' \
    --post-data '{"id":"default","enabled":false,"interval_seconds":60}' "$base/keepalive/rules" >/dev/null
  add_rule "$base" first 192.0.2.1
  add_rule "$base" second 192.0.2.2
  expect "$base" "$two_exits" "two different exits must both be scheduled"
  check_lock_dir
  check_competitor

  # A lock file surviving recreation does not prove that the new process holds it.
  remove_container
  start "$@"
  expect "$base" "$two_exits" "enabled rules must resume after the container is recreated"
  check_lock_dir
  check_competitor
  remove_container
  docker volume rm "$volume" >/dev/null
  volume=""
  echo "Reconnect locks work for the default container user with $config_home."
}

# Never set the variable for the default case. Each case uses a fresh /data.
check_volume /data/.config
check_volume /data/custom --env XDG_CONFIG_HOME=/data/custom
