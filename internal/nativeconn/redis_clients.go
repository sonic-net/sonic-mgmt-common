package nativeconn

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Azure/sonic-mgmt-common/redisconn"
	redis9 "github.com/redis/go-redis/v9"
)

func testReconnect(t *testing.T, newClient func(*redis9.Options) *redis9.Client) {
	f := setup(t, false)
	address := f.socket
	ctx := context.Background()
	v9 := newClient(&redis9.Options{Network: "unix", Addr: address, DB: 6, DialTimeout: time.Second})
	defer v9.Close()
	if opts := v9.Options(); opts.Network != "unix" || opts.Addr != address || opts.DB != 6 || opts.DialTimeout != time.Second {
		t.Fatal("factory changed selected connection options", opts)
	}
	if err := v9.Set(ctx, "reconnect-key", "value", 0).Err(); err != nil {
		t.Fatal(err)
	}
	pipe := v9.Pipeline()
	pipe.HSet(ctx, "pipeline", "field", "value")
	if _, err := pipe.Exec(ctx); err != nil {
		t.Fatal(err)
	}
	sub := v9.PSubscribe(ctx, "go-auth-events")
	defer sub.Close()
	if _, err := sub.ReceiveTimeout(ctx, time.Second); err != nil {
		t.Fatal(err)
	}
	if err := v9.Publish(ctx, "go-auth-events", "message").Err(); err != nil {
		t.Fatal(err)
	}
	if _, err := sub.ReceiveTimeout(ctx, time.Second); err != nil {
		t.Fatal(err)
	}
	control, err := redisconn.DialUnixContext(ctx, address, time.Second, true)
	if err != nil {
		t.Fatal(err)
	}
	defer control.Close()
	if reply, err := command(control, "CLIENT", "KILL", "TYPE", "normal", "SKIPME", "yes"); err != nil || !strings.HasPrefix(reply, ":") {
		t.Fatal(reply, err)
	}
	var value string
	for attempt := 0; attempt < 3; attempt++ {
		value, err = v9.Get(ctx, "reconnect-key").Result()
		if err == nil {
			break
		}
	}
	if err != nil || value != "value" {
		t.Fatal(value, err)
	}
	if err := v9.Set(ctx, "after-reconnect", "value", 0).Err(); err != nil {
		t.Fatal("reconnected client lost writer access", err)
	}
	write(t, testSecret, []byte("wrong-password"), 0400)
	if reply, err := command(control, "CLIENT", "KILL", "TYPE", "normal", "SKIPME", "yes"); err != nil || !strings.HasPrefix(reply, ":") {
		t.Fatal(reply, err)
	}
	v9.Set(ctx, "forbidden", "value", 0)
	if err := v9.Set(ctx, "forbidden", "value", 0).Err(); err == nil || !strings.Contains(err.Error(), "authentication") {
		t.Fatal("v9 did not reject new authentication", err)
	}
}

// Run checks protected Unix writes and the caller's unselected TCP/TLS paths.
// Callers must use their production factory and must not run this suite in parallel.
func Run(t *testing.T, newClient func(*redis9.Options) *redis9.Client) {
	t.Helper()
	t.Run("DialTimeout", func(t *testing.T) { testDialTimeout(t, newClient) })
	t.Run("UnixReconnect", func(t *testing.T) { testReconnect(t, newClient) })
	t.Run("TCP", func(t *testing.T) { testUnselectedTransport(t, newClient, false, false) })
	t.Run("TLS", func(t *testing.T) { testUnselectedTransport(t, newClient, true, false) })
	t.Run("UnixTLSCustomDialer", func(t *testing.T) { testUnselectedTransport(t, newClient, true, true) })
}

func testDialTimeout(t *testing.T, newClient func(*redis9.Options) *redis9.Client) {
	f := setup(t, false)
	for _, tc := range []struct {
		name                   string
		configured, normalized time.Duration
	}{
		{"Default", 0, 5 * time.Second},
		{"Explicit", time.Second, time.Second},
		{"Disabled", -1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := newClient(&redis9.Options{Network: "unix", Addr: f.socket, DB: 6, DialTimeout: tc.configured})
			defer client.Close()
			if err := client.Set(context.Background(), "timeout-key", "value", 0).Err(); err != nil {
				t.Fatal(err)
			}
			if got := client.Options().DialTimeout; got != tc.normalized {
				t.Fatalf("dial timeout = %v, want %v", got, tc.normalized)
			}
		})
	}
}
