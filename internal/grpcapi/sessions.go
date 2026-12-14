package grpcapi

import (
	"context"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
	"github.com/PapilioVPN/openvpn-node-bridge/internal/grpcapi/nodev1"
)

func (c *Client) Validate(ctx context.Context) (contract.Validation, error) {
	out, err := c.rpc.Validate(ctx, &nodev1.ValidateRequest{})
	if err != nil {
		return contract.Validation{}, operationError(err)
	}
	return contract.Validation{Valid: out.GetValid(), Issue: out.GetIssue()}, nil
}

func (c *Client) ListSessions(ctx context.Context, id string) (contract.Sessions, error) {
	out, err := c.rpc.ListSessions(ctx, &nodev1.ListSessionsRequest{ExecutionId: id})
	if err != nil {
		return contract.Sessions{}, operationError(err)
	}
	rows := make([]contract.Session, 0, len(out.GetSessions()))
	for _, row := range out.GetSessions() {
		rows = append(rows, contract.Session{ID: row.GetId(), CommonName: row.GetCommonName(), Username: row.GetUsername(),
			RemoteAddress: row.GetRemoteAddress(), TunnelIPv4: row.GetTunnelIpv4(), TunnelIPv6: row.GetTunnelIpv6(),
			ReceivedBytes: row.GetReceivedBytes(), SentBytes: row.GetSentBytes(), ConnectedAt: row.GetConnectedAt(), Cipher: row.GetCipher()})
	}
	return contract.Sessions{ExecutionID: out.GetExecutionId(), ObservedAt: out.GetObservedAt(), Sessions: rows}, nil
}

func (c *Client) DisconnectSession(ctx context.Context, id string, sessionID uint64) (contract.DisconnectResult, error) {
	out, err := c.rpc.DisconnectSession(ctx, &nodev1.DisconnectSessionRequest{ExecutionId: id, SessionId: &sessionID})
	if err != nil {
		return contract.DisconnectResult{}, operationError(err)
	}
	return contract.DisconnectResult{Disconnected: out.GetDisconnected()}, nil
}
