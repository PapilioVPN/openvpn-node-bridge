#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
schema=internal/grpcapi/nodev1
mapping=Mopenvpn_node.proto=github.com/PapilioVPN/openvpn-node-bridge/internal/grpcapi/nodev1
protoc -I "$schema" --go_out="paths=source_relative,$mapping:$schema" \
  --go-grpc_out="paths=source_relative,$mapping:$schema" "$schema/openvpn_node.proto"
