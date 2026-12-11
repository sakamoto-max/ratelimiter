package config

import (
	"errors"
	"log"
	"os"
	"strconv"

	"github.com/go-playground/validator/v10"
)

type Config struct {
	STAGE    string
	Grpc     GrpcConfig
	Redis    RedisConfig
	Postgres PostgresConfig
	Http     HTTPConfig
	Auth     AuthConfig
}

type GrpcConfig struct {
	Port string `validate:"required"`
}

type HTTPConfig struct {
	Port string `validate:"required"`
}

type RedisConfig struct {
	// Host                     string `validate:"required"`
	// Port                     string `validate:"required"`
	Host_1                   string `validate:"required"`
	Port_1                   string `validate:"required"`
	Host_2                   string `validate:"required"`
	Port_2                   string `validate:"required"`
	Host_3                   string `validate:"required"`
	Port_3                   string `validate:"required"`
	Host_4                   string `validate:"required"`
	Port_4                   string `validate:"required"`
	Host_5                   string `validate:"required"`
	Port_5                   string `validate:"required"`
	Host_6                   string `validate:"required"`
	Port_6                   string `validate:"required"`
	Db                       string `validate:"required"`
	UserName                 string `validate:"required"`
	Password                 string
	PoolSize                 int `validate:"required"`
	MinIdleConns             int `validate:"required"`
	MaxIdleConns             int `validate:"required"`
	ConnMaxIdleTimeInSeconds int `validate:"required"`
	ConnMaxLifetimeInSeconds int `validate:"required"`
}

type PostgresConfig struct {
	Host     string `validate:"required"`
	Port     string `validate:"required"`
	Db       string `validate:"required"`
	UserName string `validate:"required"`
	Password string `validate:"required"`
	SSLmode  string `validate:"required"`
}

type AuthConfig struct {
	SecretKey string `validate:"required"`
}

func New() *Config {

	// env.LoadEnv("../../app.env")

	stage := os.Getenv("STAGE")
	if stage == "" {
		log.Fatalf("failed to get : %v from env", "STAGE")
	}

	grpcConfig := GrpcConfig{
		Port: os.Getenv("GRPC_PORT"),
	}

	// redisHost := os.Getenv("REDIS_HOST")
	// port := os.Getenv("REDIS_PORT")
	db := os.Getenv("REDIS_DB")
	username := os.Getenv("REDIS_USERNAME")
	password := os.Getenv("REDIS_PASSWORD")
	poolSizeStr := os.Getenv("REDIS_POOL_SIZE")
	redisPoolSize, err := strconv.Atoi(poolSizeStr)
	if err != nil {
		log.Fatalf("failed to parse REDIS_POOL_SIZE: %v", err)
	}
	minIdleConns, err := strconv.Atoi(os.Getenv("REDIS_MIN_IDLE_CONNS"))
	if err != nil {
		log.Fatalf("failed to parse REDIS_MIN_IDLE_CONNS: %v", err)
	}
	maxIdleConns, err := strconv.Atoi(os.Getenv("REDIS_MAX_IDLE_CONNS"))
	if err != nil {
		log.Fatalf("failed to parse REDIS_MAX_IDLE_CONNS: %v", err)
	}
	connMaxIdleTime, err := strconv.Atoi(os.Getenv("REDIS_CONN_MAX_IDLE_LIFE_TIME_IN_SECONDS"))
	if err != nil {
		log.Fatalf("failed to parse : %v", err)
	}
	connMaxLifetime, err := strconv.Atoi(os.Getenv("REDIS_CONN_MAX_LIFE_TIME_IN_SECONDS"))
	if err != nil {
		log.Fatalf("failed to parse REDIS_CONN_MAX_LIFE_TIME_IN_SECONDS: %v", err)
	}

	redisConfig := RedisConfig{
		Host_1:                   os.Getenv("REDIS_HOST_1"),
		Port_1:                   os.Getenv("REDIS_PORT_1"),
		Host_2:                   os.Getenv("REDIS_HOST_2"),
		Port_2:                   os.Getenv("REDIS_PORT_2"),
		Host_3:                   os.Getenv("REDIS_HOST_3"),
		Port_3:                   os.Getenv("REDIS_PORT_3"),
		Host_4:                   os.Getenv("REDIS_HOST_4"),
		Port_4:                   os.Getenv("REDIS_PORT_4"),
		Host_5:                   os.Getenv("REDIS_HOST_5"),
		Port_5:                   os.Getenv("REDIS_PORT_5"),
		Host_6:                   os.Getenv("REDIS_HOST_6"),
		Port_6:                   os.Getenv("REDIS_PORT_6"),
		Db:                       db,
		UserName:                 username,
		Password:                 password,
		PoolSize:                 redisPoolSize,
		MinIdleConns:             minIdleConns,
		MaxIdleConns:             maxIdleConns,
		ConnMaxIdleTimeInSeconds: connMaxIdleTime,
		ConnMaxLifetimeInSeconds: connMaxLifetime,
	}

	postgresConfig := PostgresConfig{
		Host:     os.Getenv("POSTGRES_HOST"),
		Port:     os.Getenv("POSTGRES_PORT"),
		Db:       os.Getenv("POSTGRES_DB"),
		UserName: os.Getenv("POSTGRES_USERNAME"),
		Password: os.Getenv("POSTGRES_PASSWORD"),
		SSLmode:  os.Getenv("POSTGRES_SSL_MODE"),
	}

	httpConfig := HTTPConfig{
		Port: os.Getenv("HTTP_PORT"),
	}

	authConfig := AuthConfig{
		SecretKey: os.Getenv("SECRET_KEY"),
	}

	config := Config{
		STAGE:    stage,
		Grpc:     grpcConfig,
		Redis:    redisConfig,
		Postgres: postgresConfig,
		Http:     httpConfig,
		Auth:     authConfig,
	}

	newValidator := validator.New()

	err = newValidator.Struct(config)
	if err != nil {
		var validatorErr validator.ValidationErrors
		if errors.As(err, &validatorErr) {
			log.Fatalf("failed to get : %v from env", validatorErr.Error())
		}
	}

	return &config
}
