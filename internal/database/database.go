package database

import (
	"context"
	"fmt"
	"log"
	"github.com/sakamoto-max/ratelimiter/internal/config"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var luaScript = `
	local key = KEYS[1]
	local bucket_size = tonumber(ARGV[1])
	local refill_per_sec = tonumber(ARGV[2])
	local now_ms = tonumber(ARGV[3])
	local interval_sec = tonumber(ARGV[4])

	local rcall = redis.call

	local data = rcall("HMGET", key, "t", "u")

	if data[1] == false then
    	local tokens = bucket_size - 1
    	rcall("HSET", key, "t", tokens, "u", now_ms)
    	rcall("PEXPIRE", key, interval_sec * 1000 + 1000)
    	return {1, tostring(tokens)}
	end

	local tokens_left = tonumber(data[1])
	local last_updated = tonumber(data[2])

	local elapsed_ms = now_ms - last_updated
	local tokens_to_refill = elapsed_ms * refill_per_sec / 1000

	tokens_left = math.min(bucket_size, tokens_left + tokens_to_refill)

	if tokens_left >= 1 then
    	tokens_left = tokens_left - 1
    	rcall("HSET", key, "t", tokens_left, "u", now_ms)
    	return {1, tostring(tokens_left)}
	else
    	return {0, tostring(tokens_left)}
	end
`

func NewRedisClient(config *config.Config) *redis.ClusterClient {

	// redisUrl := fmt.Sprintf("redis://%v:%v@%v:%v/%v", config.Redis.UserName, config.Redis.Password, config.Redis.Host, config.Redis.Port, config.Redis.Db)

	// opts = redis.Options{
	// 	Addrs: []string{
		// },
		
	client := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: []string{
			fmt.Sprintf("%v:%v", config.Redis.Host_1, config.Redis.Port_1),
			fmt.Sprintf("%v:%v", config.Redis.Host_2, config.Redis.Port_2),
			fmt.Sprintf("%v:%v", config.Redis.Host_3, config.Redis.Port_3),
			fmt.Sprintf("%v:%v", config.Redis.Host_4, config.Redis.Port_4),
			fmt.Sprintf("%v:%v", config.Redis.Host_5, config.Redis.Port_5),
			fmt.Sprintf("%v:%v", config.Redis.Host_6, config.Redis.Port_6),
		},
		RouteByLatency : true,
		RouteRandomly : false,
		PoolSize: config.Redis.PoolSize,
		MinIdleConns: config.Redis.MinIdleConns,
	})


	// opts, err := redis.ParseURL(redisUrl)
	// if err != nil {
	// 	log.Fatalf("failed to create redis client : %v", err)
	// }

	// opts.PoolSize = config.Redis.PoolSize
	// opts.MinIdleConns = config.Redis.MinIdleConns
	// opts.MaxIdleConns = config.Redis.MaxIdleConns
	// opts.ConnMaxIdleTime = time.Second * time.Duration(config.Redis.ConnMaxIdleTimeInSeconds)
	// opts.ConnMaxLifetime = time.Second * time.Duration(config.Redis.ConnMaxLifetimeInSeconds)

	// client := redis.NewClient(opts)
	return client
}

func NewPostgresPool(config *config.Config) *pgxpool.Pool {
	postgresUrl := fmt.Sprintf(
		"postgres://%v:%v@%v:%v/%v?sslmode=%v", 
		config.Postgres.UserName, 
		config.Postgres.Password, 
		config.Postgres.Host, 
		config.Postgres.Port, 
		config.Postgres.Db, 
		config.Postgres.SSLmode,
	)

	pgxConfig, err := pgxpool.ParseConfig(postgresUrl)
	if err != nil {
		log.Fatalf("failed to parse postgres config : %v", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), pgxConfig)
	if err != nil {
		log.Fatalf("failed to create postgres pool : %v", err)
	}

	ctxForPing, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()

	err = pool.Ping(ctxForPing)
	if err != nil {
		log.Fatalf("failed to ping postgres : %v", err)
	}

	return pool
}

func RegisterLuaScripInRedis(ctx context.Context, client *redis.ClusterClient) (string, error) {
	shaScript, err := client.ScriptLoad(ctx, luaScript).Result()
	if err != nil {
		return "", fmt.Errorf("failed to register the LUA script in Redis : %w", err)
	}

	return shaScript, nil
}