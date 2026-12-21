package db

import (
	"net"
	"strconv"
	"testing"

	"github.com/Azure/sonic-mgmt-common/internal/nativeconn"
	"github.com/redis/go-redis/v9"
)

func TestNativeRedisClient(t *testing.T) {
	t.Run("ExplicitOptions", func(t *testing.T) {
		nativeconn.Run(t, createRedisClientWithOpts)
	})
	t.Run("ConfiguredDatabase", func(t *testing.T) {
		nativeconn.Run(t, func(opts *redis.Options) *redis.Client {
			previousConfig, previousOptions, previousReconfigure := dbConfigMap, dbRedisOptsConfig, reconfigureRedisOptsConfig
			defer func() {
				dbConfigMap, dbRedisOptsConfig, reconfigureRedisOptsConfig = previousConfig, previousOptions, previousReconfigure
			}()
			instance := map[string]interface{}{}
			if opts.Network == "unix" {
				instance["unix_socket_path"] = opts.Addr
			} else {
				host, port, err := net.SplitHostPort(opts.Addr)
				if err != nil {
					t.Fatal(err)
				}
				number, err := strconv.Atoi(port)
				if err != nil {
					t.Fatal(err)
				}
				instance["hostname"], instance["port"] = host, float64(number)
			}
			dbConfigMap = map[string]interface{}{
				"INSTANCES": map[string]interface{}{"redis": instance},
				"DATABASES": map[string]interface{}{"STATE_DB": map[string]interface{}{
					"id": float64(opts.DB), "separator": "|", "instance": "redis",
				}},
			}
			dbRedisOptsConfig, reconfigureRedisOptsConfig = &_DBRedisOptsConfig{opts: *opts}, false
			return createRedisClient(StateDB, opts.PoolSize)
		})
	})
}
