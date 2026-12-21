package redisconn

import (
	"context"
	"net"
	"time"

	"github.com/redis/go-redis/v9"
)

// ConfigureUnixAuth installs the native authentication dialer for an explicitly
// selected Unix socket. The native connector owns dialing for that transport,
// including when the caller supplied a custom dialer.
func ConfigureUnixAuth(opts *redis.Options) {
	if opts.Network != "unix" || opts.TLSConfig != nil {
		return
	}

	// Match go-redis defaults before NewClient normalizes the options.
	timeout := opts.DialTimeout
	switch {
	case timeout == 0:
		timeout = 5 * time.Second
	case timeout < 0:
		timeout = 0
	}
	opts.Dialer = func(ctx context.Context, _ string, address string) (net.Conn, error) {
		return DialUnixContext(ctx, address, timeout, true)
	}
}
