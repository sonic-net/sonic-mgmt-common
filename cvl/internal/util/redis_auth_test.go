package util

import (
	"net"
	"strconv"
	"testing"

	"github.com/Azure/sonic-mgmt-common/internal/nativeconn"
	"github.com/redis/go-redis/v9"
)

func TestNativeRedisClient(t *testing.T) {
	nativeconn.Run(t, func(opts *redis.Options) *redis.Client {
		previousConfig, previousOptions := sonic_db_config, redisOptions
		defer func() { sonic_db_config, redisOptions = previousConfig, previousOptions }()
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
		sonic_db_config = map[string]interface{}{
			"INSTANCES": map[string]interface{}{"redis": instance},
			"DATABASES": map[string]interface{}{"AUTH_TEST_DB": map[string]interface{}{
				"id": float64(opts.DB), "separator": "|", "instance": "redis",
			}},
		}
		UpdateRedisOptions(opts)
		return NewDbClient("AUTH_TEST_DB")
	})
}
