# Contributing to OpenVPN Node Bridge

The public client lives in `bridge`. It builds independently with the Go
toolchain in go.mod. The checks use a separate OpenVPN Node executable.

```bash
export GOWORK=off
go mod tidy -diff
go vet ./...
go test -race -count=1 ./...
bash scripts/ci/native-test.sh /absolute/path/openvpn-node
```

The native suite uses disposable Linux network namespaces, TUN, OpenVPN,
iproute2, ping and OpenSSL. Run `bash scripts/ci/generate-grpc.sh` with
protoc 32.1, protoc-gen-go 1.36.12 and protoc-gen-go-grpc 1.6.1.

The Checks workflow verifies both transports and a clean consumer against
the exact Node release selected by `scripts/ci/node-release.txt`. After
publication the release workflow resolves the tag in a clean module and
runs the README example.
