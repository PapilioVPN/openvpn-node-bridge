package bridge

import (
	"context"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
)

type RevocationStatus = contract.Status

// Revocation reads the stored signed list's metadata.
func (c *Client) Revocation(ctx context.Context) (RevocationStatus, error) {
	return c.api.Revocation(ctx)
}

// ReplaceRevocation atomically applies a newer signed list.
func (c *Client) ReplaceRevocation(ctx context.Context, signedPEM []byte) (RevocationStatus, error) {
	return c.api.ReplaceRevocation(ctx, signedPEM)
}
