package integration_test

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/PapilioVPN/openvpn-node-bridge/bridge"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type fixture struct {
	dir, binary, filename, profile, network string
	port                                    int
	netPID                                  int
	client                                  *bridge.Client
	node                                    *process
}

func newFixture(t *testing.T, node, binary, transport, network string, options ...string) fixture {
	t.Helper()
	dir, err := os.MkdirTemp("", "pvn-ovpn-it-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	run(t, dir, "ip", "link", "set", "lo", "up")
	run(t, dir, "ip", "link", "add", "dummy-pvn", "type", "dummy")
	t.Cleanup(func() { _ = exec.Command("ip", "link", "del", "dummy-pvn").Run() })
	clientNet := launch(t, exec.Command("unshare", "--net", "sleep", "60"))
	pid := clientNet.cmd.Process.Pid
	parentNS, err := os.Readlink("/proc/self/ns/net")
	if err != nil {
		t.Fatal(err)
	}
	wait(t, 3*time.Second, func() bool {
		link, err := os.Readlink(fmt.Sprintf("/proc/%d/ns/net", pid))
		return err == nil && link != parentNS
	})
	run(t, dir, "ip", "link", "add", "pvn-server", "type", "veth", "peer", "name", "pvn-client")
	t.Cleanup(func() { _ = exec.Command("ip", "link", "del", "pvn-server").Run() })
	run(t, dir, "ip", "link", "set", "pvn-client", "netns", strconv.Itoa(pid))
	run(t, dir, "ip", "addr", "add", "192.0.2.1/30", "dev", "pvn-server")
	run(t, dir, "ip", "link", "set", "pvn-server", "up")
	f := fixture{dir: dir, binary: binary, filename: filepath.Join(dir, "server.conf"), network: network,
		netPID: pid, port: freePort(t, network)}
	f.inClient(t, "ip", "link", "set", "lo", "up")
	f.inClient(t, "ip", "addr", "add", "192.0.2.2/30", "dev", "pvn-client")
	f.inClient(t, "ip", "link", "set", "pvn-client", "up")
	makeCertificates(t, dir)
	f.profile = fmt.Sprintf("dev tun-pvn-node\nproto %s\nlocal 192.0.2.1\nport %d\n"+
		"disable-dco\ntopology subnet\nserver 10.245.0.0 255.255.255.0\n"+
		"ca ca.crt\ncert server.crt\nkey server.key\ndh none\nverb 3\n", serverProtocol(network), f.port)
	f.writeProfile(t, f.profile)
	httpSocket, grpcSocket := filepath.Join(dir, "http.sock"), filepath.Join(dir, "grpc.sock")
	args := []string{"-openvpn", binary, "-profile", f.filename, "-runtime-dir", dir,
		"-socket", httpSocket, "-grpc-socket", grpcSocket}
	f.node = launch(t, exec.Command(node, append(args, options...)...))
	wait(t, 4*time.Second, func() bool {
		_, h := os.Stat(httpSocket)
		_, g := os.Stat(grpcSocket)
		return h == nil && g == nil
	})
	if transport == "grpc" {
		conn, err := grpc.NewClient("unix://"+grpcSocket, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		f.client, err = bridge.NewGRPC(conn)
		if err != nil {
			t.Fatal(err)
		}
	} else {
		f.client, err = bridge.New(httpSocket)
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(f.client.CloseIdleConnections)
	return f
}

func (f fixture) writeProfile(t *testing.T, config string) {
	t.Helper()
	if err := os.WriteFile(f.filename, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) connect(t *testing.T) *process {
	t.Helper()
	client := launch(t, f.clientCommand(""))
	f.waitTunnel(t)
	return client
}

func (f fixture) clientCommand(credentials string) *exec.Cmd {
	proto := f.network
	if proto == "tcp4" {
		proto = "tcp4-client"
	}
	args := []string{"-t", strconv.Itoa(f.netPID), "-n", f.binary, "--client", "--dev", "tun-pvn-peer",
		"--proto", proto, "--remote", "192.0.2.1", strconv.Itoa(f.port), "--disable-dco",
		"--ca", "ca.crt", "--remote-cert-tls", "server", "--verb", "3"}
	if credentials == "" {
		args = append(args, "--cert", "client.crt", "--key", "client.key")
	} else {
		args = append(args, "--auth-user-pass", credentials, "--auth-nocache", "--auth-retry", "none")
	}
	cmd := exec.Command("nsenter", args...)
	cmd.Dir = f.dir
	return cmd
}

func (f fixture) waitTunnel(t *testing.T) {
	t.Helper()
	wait(t, 8*time.Second, func() bool {
		check := exec.Command("nsenter", "-t", strconv.Itoa(f.netPID), "-n", "ip", "addr", "show", "tun-pvn-peer")
		out, err := check.Output()
		return err == nil && bytes.Contains(out, []byte("inet 10.245.0."))
	})
}

func (f fixture) ping(t *testing.T) {
	t.Helper()
	f.inClient(t, "ping", "-n", "-c", "2", "-i", ".1", "-W", "2", "10.245.0.1")
}

func (f fixture) inClient(t *testing.T, arguments ...string) {
	t.Helper()
	run(t, f.dir, "nsenter", append([]string{"-t", strconv.Itoa(f.netPID), "-n"}, arguments...)...)
}

func makeCertificates(t *testing.T, dir string) {
	t.Helper()
	run(t, dir, "openssl", "req", "-x509", "-newkey", "ec", "-pkeyopt", "ec_paramgen_curve:P-256",
		"-noenc", "-subj", "/CN=pvn-fixture-ca", "-keyout", "ca.key", "-out", "ca.crt",
		"-addext", "keyUsage=critical,keyCertSign,cRLSign")
	for _, role := range []string{"server", "client"} {
		run(t, dir, "openssl", "req", "-newkey", "ec", "-pkeyopt", "ec_paramgen_curve:P-256",
			"-noenc", "-subj", "/CN=fixture-"+role, "-keyout", role+".key", "-out", role+".csr")
		ext := "keyUsage=critical,digitalSignature\nextendedKeyUsage=" + role + "Auth\n"
		if err := os.WriteFile(filepath.Join(dir, role+".ext"), []byte(ext), 0600); err != nil {
			t.Fatal(err)
		}
		run(t, dir, "openssl", "x509", "-req", "-in", role+".csr", "-CA", "ca.crt", "-CAkey", "ca.key",
			"-CAcreateserial", "-out", role+".crt", "-extfile", role+".ext")
	}
}

func serverProtocol(network string) string {
	if network == "tcp4" {
		return "tcp4-server"
	}
	return network
}

func freePort(t *testing.T, network string) int {
	t.Helper()
	if network == "tcp4" {
		l, err := net.Listen("tcp4", "192.0.2.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		return l.Addr().(*net.TCPAddr).Port
	}
	l, err := net.ListenPacket("udp4", "192.0.2.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.LocalAddr().(*net.UDPAddr).Port
}

func nativeTools(t *testing.T) (string, string) {
	t.Helper()
	node, openvpn := os.Getenv("PVN_OPENVPN_NODE"), os.Getenv("PVN_OPENVPN_BINARY")
	if node == "" || openvpn == "" {
		t.Skip("run scripts/ci/native-test.sh with the Node and OpenVPN executables")
	}
	ns, err := os.Readlink("/proc/self/ns/net")
	parent := os.Getenv("PVN_OPENVPN_PARENT_NS")
	if err != nil || parent == "" || ns == parent {
		t.Fatal("the native fixture needs an isolated network namespace")
	}
	return node, openvpn
}

type process struct {
	cmd    *exec.Cmd
	log    bytes.Buffer
	exited chan struct{}
}

func launch(t *testing.T, cmd *exec.Cmd) *process {
	t.Helper()
	p := &process{cmd: cmd, exited: make(chan struct{})}
	cmd.Stdout, cmd.Stderr = &p.log, &p.log
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		_ = cmd.Wait()
		close(p.exited)
	}()
	t.Cleanup(func() {
		p.stop(t)
		if t.Failed() && p.log.Len() != 0 {
			t.Log(p.log.String())
		}
	})
	return p
}

func (p *process) stop(t *testing.T) {
	t.Helper()
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-p.exited:
	case <-time.After(4 * time.Second):
		_ = p.cmd.Process.Kill()
		<-p.exited
		t.Errorf("%s did not exit after SIGTERM", p.cmd.Path)
	}
}

func run(t *testing.T, dir, binary string, arguments ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, arguments...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v failed: %v\n%s", binary, arguments, err, output)
	}
}

func wait(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("expected native observation did not occur")
}
