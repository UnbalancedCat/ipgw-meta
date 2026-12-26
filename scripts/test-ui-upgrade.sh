#!/usr/bin/env bash
# Supplemental Linux tests for install-ui.sh. All packages, apps and processes
# belong to this fixture. No system installation or graphical session is used.
set -Eeuo pipefail
umask 077
[[ $(uname -s) == Linux && $EUID != 0 ]] || { echo "Requires non-root Linux" >&2; exit 77; }
repo=$(cd "$(dirname "$0")/.." && pwd -P)
root=$(mktemp -d /tmp/ipgw-upgrade.XXXXXXXX)
# Clients leave as soon as their private log disappears. Never signal saved
# PIDs during cleanup, even if an assertion fails midway through a case.
trap 'rm -rf "$root"' EXIT
mkdir -p "$root/bin" "$root/release" "$root/payload"
# Exercise the whole script via stdin. Redirect only the system GUI path.
sed "s|/usr/bin/ipgw-gui|$root/system/ipgw-gui|g" "$repo/install-ui.sh" >"$root/install.sh"
grep -Fq "$root/system/ipgw-gui" "$root/install.sh"

# A real process exercises /proc identity and terminal independence. In the
# identity-change case exec preserves the PID but replaces its executable.
cc -x c -o "$root/payload/ipgw-gui" - <<'EOF'
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
int main(int argc, char **argv) {
    if (argc == 2 && !strcmp(argv[1], "--help")) {
        puts("  -show\n  -minimized");
        return 0;
    }
    if (chdir(getenv("HOME"))) return 1;
    FILE *log = fopen("starts", "a");
    if (!log) return 1;
    fprintf(log, "%d %s %s\n", getpid(), argv[0], argc > 1 ? argv[1] : "");
    fclose(log);
    if (!access("fail-launch", F_OK)) return 1;
    alarm(45);
    while (!access("starts", F_OK)) {
        if (!access("change", F_OK) && !unlink("change")) {
            execl("./other/ipgw-gui", "ipgw-gui", (char *)NULL);
            return 1;
        }
        usleep(20000);
    }
    return 0;
}
EOF
cp "$root/payload/ipgw-gui" "$root/release/ipgw-gui-linux-amd64.deb"
cp "$root/payload/ipgw-gui" "$root/release/ipgw-gui-darwin-arm64.zip"
printf '[Desktop Entry]\nName=New GUI\nExec=ipgw-gui\n' >"$root/payload/ipgw-meta.desktop"
tar -czf "$root/release/ipgw-gui-linux-amd64.tar.gz" -C "$root/payload" ipgw-gui ipgw-meta.desktop
echo "web fixture" >"$root/payload/ipgw-web"
tar -czf "$root/release/ipgw-web-linux-amd64.tar.gz" -C "$root/payload" ipgw-web
(cd "$root/release" && sha256sum ipgw-* >SHA256SUMS)

# Fake package and GUI commands never invoke their real counterparts.
cat >"$root/bin/fixture" <<'EOF'
#!/bin/bash
set -eu
case ${0##*/} in
    stat)
        if [[ $CASE == mac* && $1 == -f && $2 == '%d:%i' ]]; then
            exec /usr/bin/stat -c '%d:%i' "$3"
        fi
        exec /usr/bin/stat "$@" ;;
    uname)
        case "$CASE:$1" in
            mac*:-s) echo Darwin ;;
            mac*:-m) echo arm64 ;;
            *) /usr/bin/uname "$@" ;;
        esac ;;
    curl)
        while (($#)); do
            case $1 in
                https://*) asset=${1##*/} ;;
                -o) out=$2; shift ;;
            esac
            shift
        done
        [[ $out == "$HOME/tmp/"* && $asset != */* ]]
        touch "$HOME/download"
        cp "$ROOT/release/$asset" "$out"
        if [[ $CASE == corrupt && $asset == *.deb || $CASE == all && $asset == *web*.tar.gz ]]; then
            echo corrupt >>"$out"
        fi ;;
    dpkg) exit 1 ;;
    dpkg-deb) [[ $1 == -f && $3 == Version ]]; echo 9.9.9 ;;
    sudo)
        [[ $1 == env && $2 == DEBIAN_FRONTEND=noninteractive && $3 == apt-get ]]
        touch "$HOME/authorized"
        [[ $CASE != cancel ]] || exit 1
        if [[ $CASE == late-legacy ]]; then
            "$HOME/.local/bin/ipgw-gui" </dev/null >/dev/null 2>&1 &
            echo "$!" >"$HOME/late-pid"
            for ((i=0; i<100; i++)); do
                [[ -s $HOME/starts ]] && break
                sleep .03
            done
            [[ -s $HOME/starts ]]
        fi
        exec "$ROOT/bin/apt-get" "${@:4}" ;;
    apt-get)
        [[ $1 == install && $2 == -y && $3 == "$HOME/tmp/"*/ipgw-gui-linux-amd64.deb ]]
        touch "$HOME/apt"
        [[ $CASE != failure ]] || exit 100
        if [[ $CASE != missing ]]; then install -m 755 "$3" "$ROOT/system/ipgw-gui"; fi
        if [[ $CASE == identity || $CASE == concurrent ]]; then
            if [[ $CASE == identity ]]; then
                touch "$HOME/change"
            else
                "$ROOT/system/ipgw-gui" --minimized </dev/null >/dev/null 2>&1 &
                echo "$!" >"$HOME/competitor"
            fi
            for ((i=0; i<100; i++)); do
                [[ $(wc -l <"$HOME/starts") == 2 ]] && exit 0
                sleep .03
            done
            exit 1
        fi ;;
    dpkg-query)
        case "$*" in
            *Status*) if [[ $CASE == unpacked ]]; then echo "install ok unpacked"; else echo "install ok installed"; fi ;;
            *Version*) if [[ $CASE == mismatch ]]; then echo 8.8.8; else echo 9.9.9; fi ;;
            *) exit 1 ;;
        esac ;;
    pgrep)
        found=1
        while read -r pid; do
            case $(readlink "/proc/$pid/exe" || true) in "$ROOT/"*) echo "$pid"; found=0 ;; esac
        done < <(/usr/bin/pgrep "$@" || true)
        exit "$found" ;;
    pkill) echo "$*" >>"$HOME/pkill" ;;
    unzip)
        [[ $1 == -qo && $3 == -d && $4 == "$HOME/tmp/"* ]]
        install -D -m 755 "$2" "$4/IPGW-Meta.app/Contents/MacOS/ipgw-gui" ;;
    mv)
        if [[ $CASE == tar-replacement-failure && $3 == "$HOME/.local/bin/ipgw-gui" ]]; then
            [[ $2 == "$HOME/.local/bin/.ipgw-gui."* && -x $2 ]]
            echo "$2" >"$HOME/staged"
            exit 1
        fi
        if [[ $CASE == mac* && ${!#} == "$HOME/Applications/IPGW-Meta.app" ]]; then
            echo "move" >>"$HOME/moves"
            if [[ $CASE == mac-rollback-failure || $(wc -l <"$HOME/moves") == 1 ]]; then
                exit 1
            fi
        fi
        exec /bin/mv "$@" ;;
    open) touch "$HOME/opened" ;;
    xprop|launchctl|xattr|gtk-update-icon-cache|update-desktop-database) exit 1 ;;
    *) exit 1 ;;
esac
EOF
chmod 700 "$root/bin/fixture"
for cmd in stat uname curl dpkg dpkg-deb sudo apt-get dpkg-query pkill pgrep unzip mv open xprop launchctl xattr gtk-update-icon-cache update-desktop-database; do
    ln -s fixture "$root/bin/$cmd"
done

prepare() {
    name=$1
    HOME="$root/$name"
    legacy="$HOME/.local/bin/ipgw-gui"
    desktop="$HOME/.local/share/applications/ipgw-meta.desktop"
    autostart="$HOME/.config/autostart/ipgw-meta.desktop"
    system="$root/system/ipgw-gui"
    mkdir -p "$HOME/tmp" "$HOME/other" "$(dirname "$desktop")" "$(dirname "$autostart")" "$root/system"
    rm -f "$system"
    install -D -m 755 "$root/payload/ipgw-gui" "$legacy"
    printf '[Desktop Entry]\nExec=%s\n' "$legacy" >"$desktop"
    printf '[Desktop Entry]\nExec="%s"\n' "$legacy" >"$autostart"
}
start_old() {
    local target="${1:-$legacy}"
    env -i PATH=/usr/bin:/bin HOME="$HOME" DISPLAY="${2:-:815}" "$target" &
    old=$!
    for ((i=0; i<100; i++)); do
        if [[ -s $HOME/starts && /proc/$old/exe -ef $target ]]; then return; fi
        sleep .02
    done
    return 1
}
run() {
    local expected=$1 rc=0
    shift
    env -i PATH="$root/bin:/usr/bin:/bin" HOME="$HOME" DISPLAY=:815 TMPDIR="$HOME/tmp" \
        CASE="$name" ROOT="$root" bash -s -- --version ui-v9.9.9 "$@" \
        <"$root/install.sh" >"$HOME/output" 2>&1 || rc=$?
    if [[ $rc != "$expected" ]]; then
        echo "$name got exit $rc, expected $expected" >&2
        cat "$HOME/output" >&2
        return 1
    fi
}
trap 'echo "FAIL ${name:-setup} at line $LINENO" >&2' ERR
stop_old() {
    [[ /proc/$old/exe -ef "$1" ]]
    rm "$HOME/starts"
    wait "$old"
}

for name in cancel failure mismatch unpacked missing corrupt; do
    prepare "$name"
    start_old
    case $name in
        failure) run 100 ;;
        *) run 1 ;;
    esac
    case $name in
        cancel) [[ -e $HOME/authorized && ! -e $HOME/apt ]] ;;
        corrupt) [[ ! -e $HOME/authorized ]]; grep -q 'SHA256 mismatch' "$HOME/output" ;;
        *) [[ -e $HOME/apt ]] ;;
    esac
    [[ -f $desktop && ! -e $HOME/pkill && $(wc -l <"$HOME/starts") == 1 ]]
    grep -Fxq "Exec=\"$legacy\"" "$autostart"
    stop_old "$legacy"
    echo "ok   $name"
done

for name in migrate installed all; do
    prepare "$name"
    if [[ $name == installed ]]; then
        cp "$legacy" "$system"
        echo 'Exec=/other/ipgw-gui' >"$autostart"
        start_old "$system"
    else
        start_old
    fi
    if [[ $name == all ]]; then
        run 1 --component all
        grep -q 'SHA256 mismatch' "$HOME/output"
    else
        run 0
    fi
    [[ -e $HOME/apt && ! -e $legacy && ! -e $desktop && ! -e $HOME/pkill ]]
    if [[ $name == installed ]]; then
        grep -Fxq 'Exec=/other/ipgw-gui' "$autostart"
    else
        grep -Fxq "Exec=\"$system\"" "$autostart"
    fi
    [[ ! -e /proc/$old && $(wc -l <"$HOME/starts") == 2 ]]
    read -r new path mode < <(tail -n 1 "$HOME/starts")
    [[ $new =~ ^[0-9]+$ && $path == "$system" && $mode == --show && /proc/$new/exe -ef $system ]]
    kill -HUP "$new"
    sleep .1
    [[ /proc/$new/exe -ef $system ]]
    rm "$HOME/starts"
    echo "ok   $name"
done

prepare identity
cp "$legacy" "$HOME/other/ipgw-gui"
start_old
run 0
[[ $(wc -l <"$HOME/starts") == 2 ]]
stop_old "$HOME/other/ipgw-gui"
echo "ok   identity"

prepare concurrent
start_old
run 0
read -r competitor <"$HOME/competitor"
[[ $competitor =~ ^[0-9]+$ && /proc/$competitor/exe -ef $system ]]
[[ $(wc -l <"$HOME/starts") == 2 && ! -e $HOME/pkill ]]
grep -Fq 'restart it manually' "$HOME/output"
[[ -f $desktop ]]
stop_old "$legacy"
echo "ok   concurrent"

# A verified package alone does not make the per-user installation disposable.
for name in late-legacy other-session failed-launch custom-autostart mixed-autostart custom-menu; do
    prepare "$name"
    case $name in
        mixed-autostart)
            printf '[Desktop Action Background]\nExec="%s" --keepalive\n' "$legacy" >>"$autostart" ;;
        custom-menu)
            printf '[Desktop Entry]\nExec=/other/gui\n[Desktop Action Client]\nExec=%s\n' "$legacy" >"$desktop" ;;
        late-legacy) [[ ! -e $HOME/starts ]] ;;
        other-session) start_old "$legacy" :816 ;;
        failed-launch) start_old; touch "$HOME/fail-launch" ;;
        custom-autostart) printf '[Desktop Entry]\nExec="%s" --keepalive\n' "$legacy" >"$autostart" ;;
    esac
    sha256sum "$legacy" "$desktop" "$autostart" >"$HOME/before"
    run 0
    [[ -e $HOME/apt && -x $system && ! -e $HOME/pkill ]]
    sha256sum --check --quiet "$HOME/before"
    [[ -x $legacy ]]
    if [[ "$name" != custom-menu ]]; then grep -Fq 'Kept the previous user installation' "$HOME/output"; fi
    case $name in
        late-legacy)
            read -r late <"$HOME/late-pid"
            [[ $late =~ ^[0-9]+$ && $(wc -l <"$HOME/starts") == 1 && /proc/$late/exe -ef $legacy ]]
            rm "$HOME/starts" ;;
        other-session)
            [[ $(wc -l <"$HOME/starts") == 1 ]]
            stop_old "$legacy" ;;
        failed-launch)
            [[ ! -e /proc/$old && $(wc -l <"$HOME/starts") == 2 ]]
            read -r new path mode < <(tail -n 1 "$HOME/starts")
            [[ $path == "$system" && $mode == --show && ! -e /proc/$new/exe ]]
            grep -Fq 'restart could not be confirmed' "$HOME/output" ;;
        custom-autostart|mixed-autostart|custom-menu) [[ ! -e $HOME/starts ]] ;;
    esac
    echo "ok   $name"
done

prepare tar-replacement-failure
sha256sum "$legacy" "$desktop" "$autostart" >"$HOME/before"
start_old
run 1 --bin-dir "$HOME/.local/bin"
read -r staged <"$HOME/staged"
[[ ! -e $staged && ! -e $HOME/apt && ! -e $HOME/pkill && $(wc -l <"$HOME/starts") == 1 ]]
sha256sum --check --quiet "$HOME/before"
stop_old "$legacy"
echo "ok   tar-replacement-failure"

prepare tar-menu
(
    cd "$HOME"
    run 0 --bin-dir './app folder/bin'
)
grep -Fxq "Exec=\"$HOME/app folder/bin/ipgw-gui\"" "$desktop"
[[ -x "$HOME/app folder/bin/ipgw-gui" && ! -e $HOME/apt && ! -e $HOME/starts ]]
echo "ok   tar-menu"

prepare tar-menu-escaping
special='gui "$x" `test` \path & (v1)'
run 0 --bin-dir "$HOME/$special"
expected='gui \\"\\$x\\" \\`test\\` \\\\path & (v1)'
grep -Fxq "Exec=\"$HOME/$expected/ipgw-gui\"" "$desktop"
[[ -x "$HOME/$special/ipgw-gui" && ! -e $HOME/starts ]]
echo "ok   tar-menu-escaping"

prepare tar-menu-fields
run 0 --bin-dir "$HOME/GUI 100%u=v1"
grep -Fxq "Exec=/usr/bin/env -C \"$HOME/GUI 100%%u=v1\" \"./ipgw-gui\"" "$desktop"
[[ -x "$HOME/GUI 100%u=v1/ipgw-gui" && ! -e $HOME/starts ]]
echo "ok   tar-menu-fields"

prepare tar-menu-newline
dest="$HOME/"$'new\nExec=other\n'
run 0 --bin-dir "$dest"
[[ -x "$dest/ipgw-gui" && ! -e $HOME/starts && $(grep -c '^Exec=' "$desktop") == 1 ]]
grep -Fxq "Exec=/usr/bin/env -C \"$HOME/new\\nExec=other\\n\" \"./ipgw-gui\"" "$desktop"
echo "ok   tar-menu-newline"

prepare unrelated
echo 'Exec=/other/ipgw-gui' >"$desktop"
cp "$legacy" "$legacy.old"
run 0
[[ -x $legacy && -x $legacy.old && -f $desktop && ! -e $HOME/starts ]]
echo "ok   unrelated"

prepare invalid
run 2 --component web --launch
run 2 --uninstall --no-launch
[[ -x $legacy && ! -e $HOME/apt && ! -e $HOME/download && ! -e $HOME/pkill ]]
echo "ok   invalid options"

prepare web
run 0 --component web
[[ -x $HOME/.local/bin/ipgw-web && ! -e $HOME/apt && ! -e $HOME/starts && ! -e $HOME/pkill ]]
run 0 --uninstall --component gui
[[ ! -e $legacy && ! -e $HOME/starts && ! -e $HOME/apt ]]
echo "ok   web and uninstall"

for name in mac-replacement-failure mac-rollback-failure; do
    prepare "$name"
    app="$HOME/Applications/IPGW-Meta.app"
    mkdir -p "$app/Contents/MacOS"
    cp "$legacy" "$app/Contents/MacOS/ipgw-gui"
    touch "$app/old"
    run 1
    [[ $(wc -l <"$HOME/moves") == 2 && ! -e $HOME/opened && ! -e $HOME/pkill ]]
    if [[ $name == mac-replacement-failure ]]; then
        [[ -e $app/old ]]
    else
        [[ ! -e $app && -n $(find "$HOME/Applications" -name old -type f -print -quit) ]]
    fi
    echo "ok   $name"
done
