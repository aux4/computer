#!/usr/bin/env bash
# Local only. Run after building the core and Linux provider, with aux4, Xvfb,
# xclip, xinput, stdbuf and jq on PATH. The script never uses the host DISPLAY.
set -euo pipefail
core=$(cd "$(dirname "$0")/../package" && pwd)
linux=$(cd "${1:-$core/../../computer-linux/package}" && pwd)
arch=$(uname -m)
case $arch in aarch64) arch=arm64;; x86_64) arch=amd64;; esac
root=$(mktemp -d)
unset DISPLAY WAYLAND_DISPLAY XAUTHORITY DBUS_SESSION_BUS_ADDRESS
export HOME="$root/home" AUX4_COMPUTER_STATE_DIR="$root/state" AUX4_COMPUTER_PROVIDER=linux
mkdir "$HOME" "$root/provider"
cleanup() {
    if [[ -n ${server:-} ]]; then
        kill "$server" 2>/dev/null || true
        wait "$server" 2>/dev/null || true
    fi
    rm -rf "$root"
}
trap cleanup EXIT
cp "$core/.aux4" "$root/"
cp "$linux/.aux4" "$root/provider/"
ln -s "$core/dist/linux/$arch/aux4-computer" "$root/"
ln -s "$linux/dist/linux/$arch/aux4-computer-linux" "$root/provider/"
cd "$root/provider"
Xvfb -displayfd 3 -noreset -nolisten tcp -screen 0 640x480x24 3>"$root/display" &
server=$!
for i in {1..100}; do
    if [[ -s "$root/display" ]]; then break; fi
    sleep .05
done
read -r display < "$root/display"
[[ $display =~ ^[0-9]+$ ]]
export DISPLAY=":$display"

aux4 computer clipboard write --text 'round trip'
aux4 computer linux clipboard read --output note.txt
[[ $(cat note.txt) == 'round trip' ]]
aux4 computer screen capture --output before.png
aux4 computer clipboard write --file before.png
aux4 computer clipboard read --output copied.png
cmp before.png copied.png
aux4 computer clipboard clear
aux4 computer screen stream --limit 1 --region 0,0,10,10 | jq -e '.png | startswith("iVBOR")'

aux4 computer event watch --limit 1 --timeout 5s >events &
watcher=$!
sleep 1
aux4 computer overlay rectangle --x 20 --y 20 --width 70 --height 60 --duration 10s
wait "$watcher"
grep 'window.opened' events
aux4 computer screen capture --output after.png
aux4 computer screen diff --before before.png --after after.png | jq -e '.changed and .region.x == 18'
aux4 computer screen capture --region 15,15,20,20 --output icon.png
aux4 computer screen find --image icon.png --threshold 1 | jq -e '.found and .center.x == 25'
aux4 computer overlay clear

aux4 computer session start test --source screen --control true --timeout 30s
trap 'aux4 computer session stop test >/dev/null 2>&1 || true; cleanup' EXIT
aux4 computer wait --session test --stable 100ms --timeout 5s
aux4 computer session execute test --action 'keyboard hold' --args '{"key":"shift","duration":"10s"}' >hold 2>&1 &
action=$!
sleep 1
aux4 computer session pause test
if wait "$action"; then exit 1; fi
grep interrupted hold
aux4 computer session resume test
aux4 computer wait --session test --stable 100ms --timeout 5s
aux4 computer session snapshot test | jq -e '.state.screen != null'
