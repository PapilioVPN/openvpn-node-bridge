package bridge

import (
	"context"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
)

type UsageEntry = contract.UsageEntry
type UsagePage = contract.UsagePage

// FinalUsage reads native counters from finished sessions in sequence order.
// It returns the next cursor without acknowledging or removing any entry.
func (c *Client) FinalUsage(ctx context.Context, executionID string, afterSequence uint64, limit uint32) (UsagePage, error) {
	return c.api.FinalUsage(ctx, executionID, afterSequence, limit)
}
