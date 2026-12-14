package grpcapi

import (
	"context"

	"github.com/PapilioVPN/openvpn-node-bridge/internal/contract"
	"github.com/PapilioVPN/openvpn-node-bridge/internal/grpcapi/nodev1"
)

func (c *Client) FinalUsage(ctx context.Context, id string, after uint64, limit uint32) (contract.UsagePage, error) {
	out, err := c.rpc.FinalUsage(ctx, &nodev1.FinalUsageRequest{ExecutionId: id, AfterSequence: after, Limit: limit})
	if err != nil {
		return contract.UsagePage{}, operationError(err)
	}
	entries := make([]contract.UsageEntry, 0, len(out.GetEntries()))
	for _, record := range out.GetEntries() {
		entries = append(entries, contract.UsageEntry{Sequence: record.GetSequence(), SessionID: record.GetSessionId(),
			CommonName: record.GetCommonName(), Username: record.GetUsername(), ReceivedBytes: record.GetReceivedBytes(),
			SentBytes: record.GetSentBytes(), ObservedAt: record.GetObservedAt()})
	}
	return contract.UsagePage{ExecutionID: out.GetExecutionId(), Entries: entries,
		NextSequence: out.GetNextSequence(), HasMore: out.GetHasMore()}, nil
}
