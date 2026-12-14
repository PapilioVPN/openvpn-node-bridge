package integration_test

import (
	"errors"
	"os/exec"
	"testing"

	"github.com/PapilioVPN/openvpn-node-bridge/bridge"
)

func TestNativeLifecycle(t *testing.T) {
	nodeBinary, openvpn := nativeTools(t)
	for _, test := range []struct{ transport, network string }{{"http", "udp4"}, {"http", "tcp4"}, {"grpc", "udp4"}, {"grpc", "tcp4"}} {
		t.Run(test.transport+"-"+test.network, func(t *testing.T) {
			f := newFixture(t, nodeBinary, openvpn, test.transport, test.network)
			ctx := t.Context()
			idle, err := f.client.Info(ctx)
			if err != nil || idle.Started || idle.ExecutionID != "" || idle.NodeVersion == "" {
				t.Fatalf("idle status = %+v, %v", idle, err)
			}
			start, err := f.client.Start(ctx)
			if err != nil || !start.Info.Started || start.Reused || start.Info.State != "CONNECTED" ||
				start.Info.ExecutionID == "" || start.Info.OpenVPNVersion == "" || len(start.Info.ConfigSHA256) != 64 {
				t.Fatalf("start = %+v, %v", start, err)
			}
			info, err := f.client.Info(ctx)
			if err != nil || info != start.Info {
				t.Fatalf("info = %+v, %v", info, err)
			}
			f.connect(t)
			f.ping(t)

			repeat, err := f.client.Start(ctx)
			if err != nil || !repeat.Reused || repeat.Info != start.Info {
				t.Fatalf("reused = %+v, %v", repeat, err)
			}
			f.ping(t)
			f.writeProfile(t, f.profile+"\ntopology garbage\n")
			_, err = f.client.Start(ctx)
			requireCode(t, err, "invalid_profile")
			info, err = f.client.Info(ctx)
			if err != nil || info != start.Info {
				t.Fatalf("rejected profile changed the active execution: %+v, %v", info, err)
			}
			f.writeProfile(t, f.profile+"\n# new desired revision\n")
			next, err := f.client.Start(ctx)
			if err != nil || !next.Info.Started || next.Reused || next.Info.ExecutionID == start.Info.ExecutionID ||
				next.Info.ConfigSHA256 == start.Info.ConfigSHA256 {
				t.Fatalf("replacement = %+v, %v", next, err)
			}
			_, err = f.client.Stop(ctx, start.Info.ExecutionID)
			requireCode(t, err, "stale_execution")
			info, err = f.client.Info(ctx)
			if err != nil || info != next.Info {
				t.Fatalf("stale Stop changed the replacement: %+v, %v", info, err)
			}

			stopped, err := f.client.Stop(ctx, next.Info.ExecutionID)
			if err != nil || !stopped.Stopped {
				t.Fatalf("stop = %+v, %v", stopped, err)
			}
			idle, err = f.client.Info(ctx)
			if err != nil || idle.Started || idle.ExecutionID != "" {
				t.Fatalf("status after stop = %+v, %v", idle, err)
			}
			stopped, err = f.client.Stop(ctx, next.Info.ExecutionID)
			if err != nil || stopped.Stopped {
				t.Fatalf("retry stop = %+v, %v", stopped, err)
			}
			if exec.Command("ip", "link", "show", "tun-pvn-node").Run() == nil {
				t.Fatal("Stop left the server TUN present")
			}
			run(t, "", "ip", "link", "show", "dummy-pvn")
		})
	}
}

func TestNativeShutdownReapsChild(t *testing.T) {
	nodeBinary, openvpn := nativeTools(t)
	f := newFixture(t, nodeBinary, openvpn, "http", "udp4")
	if result, err := f.client.Start(t.Context()); err != nil || !result.Info.Started {
		t.Fatalf("start = %+v, %v", result, err)
	}
	f.node.stop(t)
	if exec.Command("ip", "link", "show", "tun-pvn-node").Run() == nil {
		t.Fatal("Node shutdown left the server TUN present")
	}
	run(t, "", "ip", "link", "show", "dummy-pvn")
}

func requireCode(t *testing.T, err error, code string) {
	t.Helper()
	var api *bridge.APIError
	if !errors.As(err, &api) || api.Code != code {
		t.Fatalf("error = %v, want %s", err, code)
	}
}
