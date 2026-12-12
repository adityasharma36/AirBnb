package config

import (
    "github.com/redis/go-redis/v9"
)

var Rdb *redis.Client

func ConnectToRedis() *redis.Client {

    Rdb = redis.NewClient(&redis.Options{
        Addr: GetString("REDIS_SERVER_URL", "localhost:6379"),
    })

    return Rdb
}