package integration_test

import (
	"strings"
	"testing"
	"time"
)

func TestNativeSessions(t *testing.T) {
	node, openvpn := nativeTools(t)
	for _, transport := range []string{"http", "grpc"} {
		t.Run(transport, func(t *testing.T) {
			f := newFixture(t, node, openvpn, transport, "udp4")
			ctx := t.Context()
			validation, err := f.client.Validate(ctx)
			if err != nil || !validation.Valid || validation.Issue != "" {
				t.Fatalf("profile validation = %+v, %v", validation, err)
			}
			if _, err := f.client.ListSessions(ctx, "none"); err == nil {
				t.Fatal("listed sessions of an idle Node")
			} else {
				requireCode(t, err, "not_running")
			}
			start, err := f.client.Start(ctx)
			if err != nil {
				t.Fatal(err)
			}
			id := start.Info.ExecutionID
			empty, err := f.client.ListSessions(ctx, id)
			if err != nil || len(empty.Sessions) != 0 || empty.ObservedAt <= 0 || empty.ExecutionID != id {
				t.Fatalf("initial snapshot = %+v, %v", empty, err)
			}
			f.connect(t)
			f.ping(t)
			report, err := f.client.ListSessions(ctx, id)
			if err != nil || len(report.Sessions) != 1 {
				t.Fatalf("snapshot = %+v, %v", report, err)
			}
			row := report.Sessions[0]
			if row.CommonName != "fixture-client" || row.Username != "" ||
				!strings.HasPrefix(row.RemoteAddress, "192.0.2.2:") ||
				!strings.HasPrefix(row.TunnelIPv4, "10.245.0.") || row.Cipher == "" ||
				row.ReceivedBytes == 0 || row.SentBytes == 0 || row.ConnectedAt <= 0 {
				t.Fatalf("session = %+v", row)
			}
			_, err = f.client.DisconnectSession(ctx, "previous-generation", row.ID)
			requireCode(t, err, "stale_execution")
			_, err = f.client.DisconnectSession(ctx, id, row.ID+100)
			requireCode(t, err, "session_not_found")

			result, err := f.client.DisconnectSession(ctx, id, row.ID)
			if err != nil || !result.Disconnected {
				t.Fatalf("disconnect = %+v, %v", result, err)
			}
			wait(t, 3*time.Second, func() bool {
				report, err := f.client.ListSessions(ctx, id)
				if err != nil {
					t.Fatal(err)
				}
				for _, session := range report.Sessions {
					if session.ID == row.ID {
						return false
					}
				}
				return true
			})
			f.writeProfile(t, f.profile+"\ntopology garbage\n")
			validation, err = f.client.Validate(ctx)
			if err != nil || validation.Valid || validation.Issue != "invalid_profile" {
				t.Fatalf("invalid profile validation = %+v, %v", validation, err)
			}
			info, err := f.client.Info(ctx)
			if err != nil || info.ExecutionID != id || !info.Started {
				t.Fatalf("validation changed process = %+v, %v", info, err)
			}
		})
	}
}
