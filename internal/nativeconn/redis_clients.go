package nativeconn

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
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
	t.Run("StalledAuth", func(t *testing.T) { testStalledAuth(t, newClient) })
	t.Run("UnixReconnect", func(t *testing.T) { testReconnect(t, newClient) })
	t.Run("PasswordlessUnixSubscription", func(t *testing.T) { testPasswordlessUnixSubscription(t, newClient) })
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

func testStalledAuth(t *testing.T, newClient func(*redis9.Options) *redis9.Client) {
	t.Helper()
	f := setup(t, false)
	address := filepath.Join(f.dir, "stall.sock")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: address, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	f.policy["unix_socket"] = address
	f.setPolicy(f.policy)

	const expected = 5 * time.Second
	const limit = 8 * time.Second
	if err := listener.SetDeadline(time.Now().Add(limit)); err != nil {
		t.Fatal(err)
	}
	username := f.policy["username"].(string)
	request := fmt.Sprintf("*3\r\n$4\r\nAUTH\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", len(username), username, len(testPassword), testPassword)
	result := make(chan error, 1)
	go func() {
		result <- func() error {
			conn, err := listener.AcceptUnix()
			if err != nil {
				return err
			}
			defer conn.Close()
			// RCM dials during construction. Subsequent dials can fail immediately.
			listener.Close()
			start := time.Now()
			if err := conn.SetReadDeadline(start.Add(limit)); err != nil {
				return err
			}
			received, err := io.ReadAll(io.LimitReader(conn, int64(len(request)+1)))
			if err != nil {
				return fmt.Errorf("waiting for the client to close the stalled AUTH connection: %w", err)
			}
			if string(received) != request {
				return fmt.Errorf("expected one AUTH request before the client closed")
			}
			if elapsed := time.Since(start); elapsed < expected-time.Second {
				return fmt.Errorf("client closed after %v, expected about %v", elapsed, expected)
			}
			return nil
		}()
	}()

	client := newClient(&redis9.Options{Network: "unix", Addr: address, DB: 6, DialerRetries: 1, MaxRetries: -1})
	defer client.Close()
	if err := client.Ping(context.Background()).Err(); err == nil {
		t.Fatal("ping succeeded without an AUTH reply")
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func testPasswordlessUnixSubscription(t *testing.T, newClient func(*redis9.Options) *redis9.Client) {
	t.Helper()
	f := setup(t, false)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	writer := newClient(&redis9.Options{Network: "unix", Addr: f.socket, DB: 6})
	defer writer.Close()
	const key = "subscribed-key"
	if err := writer.Set(ctx, key, "before", 0).Err(); err != nil {
		t.Fatal("writer setup failed", err)
	}
	// With no policy, the adapter keeps legacy passwordless dialing. An active
	// policy with a missing credential is a configuration error for root.
	if err := os.Remove(testRoot + "/local.json"); err != nil {
		t.Fatal(err)
	}
	reader := newClient(&redis9.Options{Network: "unix", Addr: f.socket, DB: 6})
	defer reader.Close()
	if value, err := reader.Get(ctx, key).Result(); err != nil || value != "before" {
		t.Fatal("passwordless Unix read failed", value, err)
	}
	if err := reader.Set(ctx, key, "unauthorized", 0).Err(); err == nil || !strings.HasPrefix(err.Error(), "NOPERM") {
		t.Fatal("expected passwordless Unix write to be denied", err)
	}

	const channel = "__keyspace@6__:" + key
	sub := reader.PSubscribe(ctx, channel)
	defer sub.Close()
	if _, err := sub.ReceiveTimeout(ctx, time.Second); err != nil {
		t.Fatal("passwordless subscription failed", err)
	}
	if err := writer.Set(ctx, key, "after", 0).Err(); err != nil {
		t.Fatal("authenticated write failed", err)
	}
	message, err := sub.ReceiveTimeout(ctx, time.Second)
	event, ok := message.(*redis9.Message)
	if err != nil || !ok || event.Channel != channel || event.Payload != "set" {
		t.Fatal("expected keyspace event from authenticated write", message, err)
	}
}
