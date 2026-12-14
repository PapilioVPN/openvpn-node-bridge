# Packages and connection

Use `github.com/PapilioVPN/openvpn-node-bridge/bridge` with Go 1.26.12
or newer. `bridge.New` takes the absolute path to the HTTP Unix socket.
Reuse the client and close idle connections when finished.
`bridge.NewGRPC` borrows a caller-owned grpc-go connection.

```go
conn, err := grpc.NewClient("unix:///run/openvpn-node/node-grpc.sock",
    grpc.WithTransportCredentials(insecure.NewCredentials()))
if err != nil {
    return err
}
defer conn.Close()
client, err := bridge.NewGRPC(conn)
```

Use the execution ID returned by Start or Info for Stop, ListSessions,
DisconnectSession, OpenLogs and FinalUsage. A timed-out Start may finish
after the client's deadline. Inspect Info before retrying. Reuse an
execution's last sequence to resume logs or read the next page of final
usage. OpenLogs owns the subscription and closes with the execution.

Both transports report the same operation errors as `*bridge.APIError`.
The native process, profile and credential verifier belong to OpenVPN
Node. See the [companion Node](https://github.com/PapilioVPN/openvpn-node).
