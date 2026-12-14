package integration_test

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestNativeCredentials(t *testing.T) {
	node, openvpn := nativeTools(t)
	dir, err := os.MkdirTemp("", "pvn-ovpn-auth-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "auth.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	api := http.NewServeMux()
	api.HandleFunc("POST /v1/verify", func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var credential struct{ Username, Password string }
		if err := json.NewDecoder(r.Body).Decode(&credential); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		allowed := credential.Username == "fixture-user" && credential.Password == "fixture-secret"
		_ = json.NewEncoder(w).Encode(map[string]bool{"allowed": allowed})
	})
	httpServer := &http.Server{Handler: api}
	go func() { _ = httpServer.Serve(listener) }()
	t.Cleanup(func() { _ = httpServer.Close() })

	f := newFixture(t, node, openvpn, "grpc", "tcp4", "-auth-socket", socket)
	start, err := f.client.Start(t.Context())
	if err != nil || !start.Info.Started {
		t.Fatalf("credential mode start = %+v, %v", start, err)
	}
	badCredentials := filepath.Join(f.dir, "bad")
	goodCredentials := filepath.Join(f.dir, "good")
	writeCredentials(t, badCredentials, "fixture-user\nwrong-secret\n")
	writeCredentials(t, goodCredentials, "fixture-user\nfixture-secret\n")
	f.expectDenied(t, badCredentials)
	client := launch(t, f.clientCommand(goodCredentials))
	f.waitTunnel(t)
	f.ping(t)
	report, err := f.client.ListSessions(t.Context(), start.Info.ExecutionID)
	if err != nil || len(report.Sessions) != 1 || report.Sessions[0].Username != "fixture-user" || calls.Load() < 2 {
		t.Fatalf("credential mode inventory = %+v, %v; verification calls=%d", report, err, calls.Load())
	}
	client.stop(t)
	if row := waitForUsage(t, f, start.Info.ExecutionID); row.Username != "fixture-user" ||
		row.ReceivedBytes == 0 || row.SentBytes == 0 || row.SessionID != report.Sessions[0].ID {
		t.Fatalf("final authenticated usage = %+v", row)
	}
	if err := httpServer.Close(); err != nil {
		t.Fatal(err)
	}
	f.expectDenied(t, goodCredentials)
}

func (f fixture) expectDenied(t *testing.T, path string) {
	t.Helper()
	process := launch(t, f.clientCommand(path))
	select {
	case <-process.exited:
		if !bytes.Contains(process.log.Bytes(), []byte("AUTH_FAILED")) {
			t.Fatalf("expected native AUTH_FAILED, got %s", process.log.String())
		}
	case <-time.After(7 * time.Second):
		t.Fatal("authentication denial did not terminate the client")
	}
}

func writeCredentials(t *testing.T, path, value string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}
