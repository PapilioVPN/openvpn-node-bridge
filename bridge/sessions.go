package bridge

import (
	"context"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
)

type Validation = contract.Validation
type Session = contract.Session
type Sessions = contract.Sessions
type DisconnectResult = contract.DisconnectResult

// Validate checks the configured profile's options without starting OpenVPN.
func (c *Client) Validate(ctx context.Context) (Validation, error) {
	return c.api.Validate(ctx)
}

// ListSessions returns an observed native session and traffic snapshot.
func (c *Client) ListSessions(ctx context.Context, executionID string) (Sessions, error) {
	return c.api.ListSessions(ctx, executionID)
}

// DisconnectSession ends one session in the supplied execution.
func (c *Client) DisconnectSession(ctx context.Context, executionID string, sessionID uint64) (DisconnectResult, error) {
	return c.api.DisconnectSession(ctx, executionID, sessionID)
}
