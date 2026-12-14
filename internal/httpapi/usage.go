package httpapi

import (
	"context"
	"net/http"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
)

func (c *Client) FinalUsage(ctx context.Context, id string, after uint64, limit uint32) (contract.UsagePage, error) {
	var result contract.UsagePage
	input := struct {
		ExecutionID   string `json:"execution_id"`
		AfterSequence uint64 `json:"after_sequence,string"`
		Limit         uint32 `json:"limit"`
	}{ExecutionID: id, AfterSequence: after, Limit: limit}
	err := c.request(ctx, http.MethodPost, "/v1/usage/final", input, &result)
	return result, err
}
