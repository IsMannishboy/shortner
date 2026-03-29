package db

import (
	s "shortner/structs"

	"github.com/jackc/pgx/v5"
)

var Storage *DB

type DB struct {
	Postgres *pgx.Conn
	Timeout  int
}

func GetDb(*s.Server) {

}
