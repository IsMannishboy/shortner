package config

import (
	"os"
	s "shortner/structs"

	"github.com/joho/godotenv"
)

func GetConfig() *s.Server {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}
	var Server s.Server
	Server.Host = os.Getenv("host")
	Server.Port = os.Getenv("port")
	Server.Postgres.Host = os.Getenv("postgres_host")
	Server.Postgres.Port = os.Getenv("postgres_port")
	Server.Postgres.User = os.Getenv("postgres_user")
	Server.Postgres.Password = os.Getenv("postgres_password")
	Server.Postgres.DBName = os.Getenv("postgres_dbname")
	Server.Postgres.Dialtimeout = os.Getenv("postgres_dialtimeout")
	Server.Postgres.Readtimeout = os.Getenv("postgres_readtimeout")
	Server.Postgres.Writetimeout = os.Getenv("postgres_writetimeout")
	Server.Redis.Host = os.Getenv("redis_host")
	Server.Redis.Port = os.Getenv("redis_port")
	Server.Redis.Password = os.Getenv("redis_password")
	Server.Redis.DB = 0
	Server.Redis.RWTimeout = os.Getenv("redis_rwtimeout")
	return &Server

}
