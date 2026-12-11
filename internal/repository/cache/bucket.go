package cache

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/sakamoto-max/ratelimiter/internal/domain"
	"github.com/sakamoto-max/ratelimiter/internal/opentel"

	"github.com/redis/go-redis/v9"
)

type BucketIface interface {
	CheckLimit(ctx context.Context, userIp string, policy domain.Policy) (*domain.UserBucket, error)
}

func newBucket(client *redis.ClusterClient, reg *prometheus.Registry, shaForScript string) *Bucket {
	return &Bucket{
		Client: client,
		shaForScript: shaForScript,
		LuaScriptExecutionTime: promauto.With(reg).NewHistogram(prometheus.HistogramOpts{
			Name: "lua_script_execution_time_in_seconds",
			Help: "Time taken to execute lua script",
			Buckets: []float64{
				0.0005, // 0.5 ms
				0.001,  // 1 ms
				0.0025, // 2.5 ms
				0.005,  // 5 ms
				0.01,   // 10 ms
				0.025,  // 25 ms
				0.05,   // 50 ms
				0.1,    // 100 ms
				0.5,    // 500 ms
				1,      // 1 s
				2,      // 2 s
			},
		},
		),
	}
}

type Bucket struct {
	Client                 *redis.ClusterClient
	LuaScriptExecutionTime prometheus.Histogram
	shaForScript string
}

func (c *Bucket) CheckLimit(ctx context.Context, userIp string, policy domain.Policy) (*domain.UserBucket, error) {

	ctx, span := opentel.CreateNewSpan(ctx, "redis_rate_limit_check")
	defer span.End()

	mainKey := fmt.Sprintf("user_ip:%v:resource_name:%v", userIp, policy.ResourceName)

	keys := []string{mainKey}

	timeStart := time.Now()

	cmd, err := c.Client.EvalSha(ctx, c.shaForScript, keys, policy.BucketSize, policy.RefillPerSecond, time.Now().UnixMilli(), policy.IntervalInSeconds).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to implement the redis script : %w", err)
	}

	c.LuaScriptExecutionTime.Observe(float64(time.Since(timeStart).Seconds()))

	data, ok := cmd.([]any)

	if !ok {
		return nil, fmt.Errorf("failed to parse the data %v from redis", data)
	}

	var allowed int64
	var tokensLeft float64

	allowed, ok = data[0].(int64)
	if !ok {
		return nil, fmt.Errorf("failed to parse the data[0] from redis")
	}

	tokensLeftStr, ok := data[1].(string)
	if !ok {
		return nil, fmt.Errorf("failed to parse the data[1] from redis")
	}

	tokensLeft, err = strconv.ParseFloat(tokensLeftStr, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse the data[1] from redis")
	}

	userBucket := domain.UserBucket{
		Allowed:                    allowed,
		TokensLeft:                 tokensLeft,
		LuaScriptExecutionTimeInMS: 0,
	}

	return &userBucket, nil
}
