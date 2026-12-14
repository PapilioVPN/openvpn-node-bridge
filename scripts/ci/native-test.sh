#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
node=$(realpath "${1:?pass the OpenVPN Node executable}")
openvpn=$(realpath "${2:-$(command -v openvpn)}")
work=$(mktemp -d)
trap 'find "$work" -depth -delete' EXIT
# The distribution's OpenVPN AppArmor profile can restrict this disposable
# fixture's sockets. Use the same binary under a separate temporary path,
# without changing the host's AppArmor policy or running instances.
install -m 0755 "$openvpn" "$work/openvpn"
"$work/openvpn" --version | sed -n '1p'
export GOWORK=off
export PVN_OPENVPN_NODE="$node"
export PVN_OPENVPN_BINARY="$work/openvpn"
export PVN_OPENVPN_PARENT_NS=$(readlink /proc/self/ns/net)
unshare --user --map-root-user --net go test -v -count=1 ./integration
