package structs

type Redis struct {
	Host      string
	Port      string
	Password  string
	DB        int
	RWTimeout string
}
type Postgres struct {
	Host         string
	Port         string
	User         string
	Password     string
	DBName       string
	Dialtimeout  string
	Readtimeout  string
	Writetimeout string
}
type Server struct {
	Host     string
	Port     string
	Postgres Postgres
	Redis    Redis
}
