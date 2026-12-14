package httpapi

import (
	"context"
	"net/http"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
)

func (c *Client) Validate(ctx context.Context) (contract.Validation, error) {
	var result contract.Validation
	err := c.request(ctx, http.MethodPost, "/v1/validate", nil, &result)
	return result, err
}

func (c *Client) ListSessions(ctx context.Context, id string) (contract.Sessions, error) {
	var result contract.Sessions
	err := c.request(ctx, http.MethodPost, "/v1/sessions/list", map[string]string{"execution_id": id}, &result)
	return result, err
}

func (c *Client) DisconnectSession(ctx context.Context, id string, sessionID uint64) (contract.DisconnectResult, error) {
	var result contract.DisconnectResult
	req := struct {
		ExecutionID string `json:"execution_id"`
		SessionID   uint64 `json:"session_id,string"`
	}{ExecutionID: id, SessionID: sessionID}
	err := c.request(ctx, http.MethodPost, "/v1/sessions/disconnect", req, &result)
	return result, err
}
