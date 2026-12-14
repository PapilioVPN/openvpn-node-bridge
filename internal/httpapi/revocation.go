package httpapi

import (
	"bytes"
	"context"
	"net/http"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
)

func (c *Client) Revocation(ctx context.Context) (contract.Status, error) {
	var out contract.Status
	err := c.request(ctx, http.MethodGet, "/v1/revocation", nil, &out)
	return out, err
}

func (c *Client) ReplaceRevocation(ctx context.Context, signedPEM []byte) (contract.Status, error) {
	var out contract.Status
	err := c.send(ctx, http.MethodPut, "/v1/revocation", "application/x-pem-file", bytes.NewReader(signedPEM), &out)
	return out, err
}
