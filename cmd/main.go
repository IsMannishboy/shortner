package main

import (
	"net/http"
	config "shortner/config"
	db "shortner/db"
	handlers "shortner/handlers"
)

func main() {
	CONFIG := config.GetConfig()
	DB := db.GetDb(CONFIG)

	http.HandleFunc("short", handlers.GetShortURLWrapper())
	http.ListenAndServe(CONFIG.Host+":"+CONFIG.Port, nil)
}
