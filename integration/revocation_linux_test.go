package integration_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeRevocation(t *testing.T) {
	node, openvpn := nativeTools(t)
	for _, transport := range []string{"http", "grpc"} {
		t.Run(transport, func(t *testing.T) {
			files := t.TempDir()
			ca := filepath.Join(files, "issuer.crt")
			list := filepath.Join(files, "active.crl")
			f := newFixture(t, node, openvpn, transport, "udp4", "-revocation-ca", ca, "-revocation-list", list)
			f.profile = strings.ReplaceAll(f.profile, "ca ca.crt\n", "")
			f.writeProfile(t, f.profile)
			certificate, err := os.ReadFile(filepath.Join(f.dir, "ca.crt"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(ca, certificate, 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
			defer cancel()
			_, err = f.client.Start(ctx)
			requireCode(t, err, "revocation_unavailable")

			initial := fixtureCRL(t, f.dir, 1, false)
			before, err := f.client.ReplaceRevocation(ctx, initial)
			if err != nil || before.Number != "1" || before.RevokedCount != 0 {
				t.Fatalf("initial CRL = %+v, %v", before, err)
			}
			start, err := f.client.Start(ctx)
			if err != nil {
				t.Fatal(err)
			}
			id := start.Info.ExecutionID
			connection := f.connect(t)
			f.ping(t)

			revision := fixtureCRL(t, f.dir, 2, true)
			after, err := f.client.ReplaceRevocation(ctx, revision)
			if err != nil || after.Number != "2" || after.RevokedCount != 1 || after.SHA256 == before.SHA256 {
				t.Fatalf("updated CRL = %+v, %v", after, err)
			}
			if retry, err := f.client.ReplaceRevocation(ctx, revision); err != nil || retry != after {
				t.Fatalf("CRL identical retry = %+v, %v", retry, err)
			}
			_, err = f.client.ReplaceRevocation(ctx, initial)
			requireCode(t, err, "revocation_rejected")
			f.ping(t)
			connection.stop(t)

			feed, err := f.client.OpenLogs(ctx, id, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer feed.Close()
			launch(t, f.clientCommand(""))
			for {
				entry, err := feed.Recv()
				if err != nil {
					t.Fatalf("no native certificate rejection: %v", err)
				}
				if strings.Contains(strings.ToLower(entry.Message), "certificate revoked") {
					break
				}
			}
			if _, err := f.client.Stop(ctx, id); err != nil {
				t.Fatal(err)
			}
			stored, err := f.client.Revocation(ctx)
			if err != nil || stored != after {
				t.Fatalf("CRL after Stop = %+v, %v", stored, err)
			}
		})
	}
}

func fixtureCRL(t *testing.T, dir string, number int64, revoked bool) []byte {
	t.Helper()
	ca := readCertificate(t, filepath.Join(dir, "ca.crt"))
	key, err := x509.ParsePKCS8PrivateKey(readPEM(t, filepath.Join(dir, "ca.key")))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Truncate(time.Second)
	list := &x509.RevocationList{Number: big.NewInt(number), ThisUpdate: now, NextUpdate: now.Add(time.Hour)}
	if revoked {
		client := readCertificate(t, filepath.Join(dir, "client.crt"))
		list.RevokedCertificateEntries = []x509.RevocationListEntry{{SerialNumber: client.SerialNumber, RevocationTime: now}}
	}
	bytes, err := x509.CreateRevocationList(rand.Reader, list, ca, key.(crypto.Signer))
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "X509 CRL", Bytes: bytes})
}

func readCertificate(t *testing.T, path string) *x509.Certificate {
	t.Helper()
	cert, err := x509.ParseCertificate(readPEM(t, path))
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

func readPEM(t *testing.T, path string) []byte {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(source)
	if block == nil {
		t.Fatalf("no PEM block in %s", path)
	}
	return block.Bytes
}
