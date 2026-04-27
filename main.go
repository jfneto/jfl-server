package main

import (
	"jfl-server/api"
	"jfl-server/db"
	"jfl-server/tcp"
)

func main() {
	// inicia o database
	db.InitDB()
	// Inicia o servidor TCP
	go tcp.StartServer(9000)

	// Inicia o servidor API
	api.StartAPI(9001) // HTTP
}
