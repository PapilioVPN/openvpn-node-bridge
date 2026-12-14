package grpcapi

import (
	"context"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
	"github.com/PapilioVPN/openvpn-node-bridge/internal/grpcapi/nodev1"
)

func (c *Client) Revocation(ctx context.Context) (contract.Status, error) {
	out, err := c.rpc.Revocation(ctx, &nodev1.RevocationRequest{})
	if err != nil {
		return contract.Status{}, operationError(err)
	}
	return revocation(out), nil
}

func (c *Client) ReplaceRevocation(ctx context.Context, signedPEM []byte) (contract.Status, error) {
	out, err := c.rpc.ReplaceRevocation(ctx, &nodev1.ReplaceRevocationRequest{SignedPem: signedPEM})
	if err != nil {
		return contract.Status{}, operationError(err)
	}
	return revocation(out), nil
}

func revocation(out *nodev1.RevocationResponse) contract.Status {
	return contract.Status{Number: out.GetNumber(), SHA256: out.GetSha256(), NextUpdate: out.GetNextUpdate(), RevokedCount: out.GetRevokedCount()}
}
