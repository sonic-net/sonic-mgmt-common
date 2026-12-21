package nativeconn

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	redis9 "github.com/redis/go-redis/v9"
)

func testUnselectedTransport(t *testing.T, newClient func(*redis9.Options) *redis9.Client, useTLS, unixOptions bool) {
	for _, customDialer := range []bool{false, true} {
		if unixOptions && !customDialer {
			continue
		}
		t.Run(fmt.Sprint(customDialer), func(t *testing.T) {
			f := setup(t, useTLS)
			// Caller-owned TCP/TLS dialing must work without local writer
			// credentials or a local authentication CA.
			if err := os.Remove(testSecret); err != nil {
				t.Fatal(err)
			}
			var roots *x509.CertPool
			var configuration *tls.Config
			if useTLS {
				certificate, err := os.ReadFile(filepath.Join(f.dir, "legacy.crt"))
				if err != nil {
					t.Fatal(err)
				}
				roots = x509.NewCertPool()
				if !roots.AppendCertsFromPEM(certificate) {
					t.Fatal("cannot load caller's certificate")
				}
				configuration = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12, SessionTicketsDisabled: true}
			}
			address := net.JoinHostPort("127.0.0.1", fmt.Sprint(f.port))
			network, target := "tcp", address
			if unixOptions {
				network, target = "unix", f.socket
			}
			forwarded := configuration
			var existing func(context.Context, string, string) (net.Conn, error)
			calls := 0
			if customDialer {
				dialer := &net.Dialer{Timeout: time.Second}
				existing = func(ctx context.Context, network, address string) (net.Conn, error) {
					calls++
					if unixOptions {
						network, address = "tcp", net.JoinHostPort("127.0.0.1", fmt.Sprint(f.port))
					}
					if useTLS {
						return (&tls.Dialer{NetDialer: dialer, Config: configuration}).DialContext(ctx, network, address)
					}
					return dialer.DialContext(ctx, network, address)
				}
				if useTLS {
					forwarded = &tls.Config{ServerName: "unused-with-custom-dialer"}
				}
			}
			ctx := context.Background()
			v9Options := &redis9.Options{Network: network, Addr: target, DB: 6, TLSConfig: forwarded, DialTimeout: time.Second}
			v9Options.Dialer = existing
			v9 := newClient(v9Options)
			defer v9.Close()
			if err := v9.Ping(ctx).Err(); err != nil {
				t.Fatal("client lost its caller-selected transport", err)
			}
			if err := v9.Get(ctx, "unselected-missing").Err(); err != redis9.Nil {
				t.Fatal("passwordless reader lost read access", err)
			}
			if err := v9.Set(ctx, "unselected-forbidden", "value", 0).Err(); err == nil || !strings.Contains(err.Error(), "NOPERM") {
				t.Fatal("unselected v9 reader received writer access", err)
			}
			if useTLS && (configuration.ServerName != "" || configuration.RootCAs != roots ||
				configuration.MinVersion != tls.VersionTLS12 || !configuration.SessionTicketsDisabled) {
				t.Fatal("caller TLS configuration was modified")
			}
			if customDialer && calls != 1 {
				t.Fatal("custom dialer was not retained", calls)
			}
		})
	}
}
