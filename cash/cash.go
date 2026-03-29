package cash

import (
	s "shortner/structs"

	redis "github.com/redis/go-redis/v9"
)

type Cash struct {
	Redis     *redis.Client
	RWTimeout int
}

func GetCash(*s.Server) {

}
