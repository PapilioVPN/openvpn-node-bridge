# OpenVPN Node Bridge

A Go client for PapilioVPN OpenVPN Node. The single public package is
`github.com/PapilioVPN/openvpn-node-bridge/bridge` and uses Go 1.26.12.

The HTTP client takes the path to the Node's private Unix socket. The
gRPC constructor takes a caller-owned grpc-go connection to the separate
private gRPC socket. Both clients expose Start, Info and Stop.

```go
client, err := bridge.New("/absolute/path/node.sock")
if err != nil {
	return err
}
defer client.CloseIdleConnections()

result, err := client.Start(ctx)
if err != nil {
	return err
}
_, err = client.Stop(ctx, result.Info.ExecutionID)
return err
```

[GNU General Public License version 3](LICENSE)
