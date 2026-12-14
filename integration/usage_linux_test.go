package integration_test

import (
	"testing"
	"time"

	"github.com/PapilioVPN/openvpn-node-bridge/bridge"
)

func TestNativeFinalCertificateUsage(t *testing.T) {
	node, openvpn := nativeTools(t)
	for _, transport := range []string{"http", "grpc"} {
		t.Run(transport, func(t *testing.T) {
			f := newFixture(t, node, openvpn, transport, "tcp4", "-certificate-usage")
			ctx := t.Context()
			start, err := f.client.Start(ctx)
			if err != nil {
				t.Fatal(err)
			}
			id := start.Info.ExecutionID
			f.connect(t)
			f.ping(t)
			active, err := f.client.ListSessions(ctx, id)
			if err != nil || len(active.Sessions) != 1 {
				t.Fatalf("active traffic = %+v, %v", active, err)
			}
			row := active.Sessions[0]
			finished, err := f.client.FinalUsage(ctx, id, 0, 1)
			if err != nil || len(finished.Entries) != 0 {
				t.Fatalf("active client counted as finished = %+v, %v", finished, err)
			}
			if _, err := f.client.DisconnectSession(ctx, id, row.ID); err != nil {
				t.Fatal(err)
			}
			entry := waitForUsage(t, f, id)
			if entry.Sequence != 1 || entry.CommonName != "fixture-client" || entry.Username != "" ||
				entry.SessionID != row.ID || entry.ReceivedBytes < row.ReceivedBytes || entry.SentBytes < row.SentBytes ||
				entry.ObservedAt <= 0 {
				t.Fatalf("native final certificate usage = %+v; last snapshot = %+v", entry, row)
			}
			if _, err := f.client.Stop(ctx, id); err != nil {
				t.Fatal(err)
			}
			stored, err := f.client.FinalUsage(ctx, id, 0, 1)
			if err != nil || len(stored.Entries) != 1 || stored.Entries[0] != entry || stored.NextSequence != entry.Sequence {
				t.Fatalf("usage read after Stop = %+v, %v", stored, err)
			}
			after, err := f.client.FinalUsage(ctx, id, stored.NextSequence, 1)
			if err != nil || len(after.Entries) != 0 || after.HasMore {
				t.Fatalf("final usage resume = %+v, %v", after, err)
			}
		})
	}
}

func waitForUsage(t *testing.T, f fixture, id string) bridge.UsageEntry {
	t.Helper()
	var result bridge.UsageEntry
	wait(t, 3*time.Second, func() bool {
		page, err := f.client.FinalUsage(t.Context(), id, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Entries) == 0 {
			return false
		}
		result = page.Entries[0]
		return true
	})
	return result
}
