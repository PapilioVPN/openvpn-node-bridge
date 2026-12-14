package bridge

import (
	"context"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
)

type LogRecord = contract.LogRecord
type LogStream = contract.LogStream

// OpenLogs follows the selected execution. Pass zero to replay its retained
// tail or the last received sequence to resume. Close releases the stream.
func (c *Client) OpenLogs(ctx context.Context, executionID string, afterSequence uint64) (LogStream, error) {
	return c.api.OpenLogs(ctx, executionID, afterSequence)
}
