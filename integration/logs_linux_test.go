package integration_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestNativeLogs(t *testing.T) {
	node, openvpn := nativeTools(t)
	for _, transport := range []string{"http", "grpc"} {
		t.Run(transport, func(t *testing.T) {
			f := newFixture(t, node, openvpn, transport, "udp4")
			ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
			defer cancel()
			start, err := f.client.Start(ctx)
			if err != nil {
				t.Fatal(err)
			}
			id := start.Info.ExecutionID
			_, err = f.client.OpenLogs(ctx, "older", 0)
			requireCode(t, err, "stale_execution")
			_, err = f.client.OpenLogs(ctx, id, 1000000)
			requireCode(t, err, "invalid_log_cursor")
			logs, err := f.client.OpenLogs(ctx, id, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer logs.Close()
			first, err := logs.Recv()
			if err != nil || first.Sequence == 0 || first.Time <= 0 || first.Message == "" {
				t.Fatalf("first native log = %+v, %v", first, err)
			}
			resumed, err := f.client.OpenLogs(ctx, id, first.Sequence)
			if err != nil {
				t.Fatal(err)
			}
			defer resumed.Close()
			next, err := resumed.Recv()
			if err != nil || next.Sequence != first.Sequence+1 {
				t.Fatalf("resumed native log = %+v, %v", next, err)
			}
			f.connect(t)
			f.ping(t)
			for {
				entry, err := resumed.Recv()
				if err != nil {
					t.Fatalf("missing live client log: %v", err)
				}
				if strings.Contains(entry.Message, "Peer Connection Initiated") {
					break
				}
			}
			if _, err := f.client.Stop(ctx, id); err != nil {
				t.Fatal(err)
			}
			for {
				if _, err := resumed.Recv(); errors.Is(err, io.EOF) {
					break
				} else if err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
