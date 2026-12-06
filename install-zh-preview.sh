#!/bin/sh
set -eu

package='tui-firewall-zh-preview_1.2.0+zhpreview4_amd64.deb'
sha256='d6699dddfd7c0744efdc44961561fede6b9f18a7f66e7ce827d31d5899905f00'
base='https://raw.githubusercontent.com/avsba001/tui-firewall/chatbox/zh-cn-preview/packages'

die() { printf '%s\n' "$*" >&2; exit 1; }
[ "$#" -le 1 ] || die 'Usage: sh install-zh-preview.sh [--verify-only]'
case ${1-} in ''|--verify-only) ;; *) die 'Usage: sh install-zh-preview.sh [--verify-only]' ;; esac
for cmd in curl dpkg sha256sum mktemp; do
    command -v "$cmd" >/dev/null 2>&1 || die "Missing required command: $cmd"
done
. /etc/os-release
[ "${ID-}" = debian ] && [ "${VERSION_ID-}" = 13 ] || die 'Requires Debian 13.'
[ "$(dpkg --print-architecture)" = amd64 ] || die 'Requires amd64.'
if [ "${1-}" != --verify-only ]; then
    [ "$(id -u)" -eq 0 ] || die 'Run this script as root (or with sudo).'
fi

tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
curl -fLSs --proto '=https' --proto-redir '=https' --retry 2 --connect-timeout 10 --max-time 120 -o "$tmp/$package" "$base/$package"
(cd "$tmp" && printf '%s  %s\n' "$sha256" "$package" | sha256sum -c -)
[ "${1-}" != --verify-only ] || exit 0
dpkg -i "$tmp/$package"
printf '%s\n' 'Test without changing the firewall: tui-firewall-zh-preview --lang zh-CN --demo=nftables'
