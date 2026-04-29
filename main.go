package main

import (
	"github.com/Angel-Castrillon/beer-api/configs/generals/router"
	"github.com/Angel-Castrillon/beer-api/configs/generals/server"
)

func main() {
	serverEcho := server.NewServer()

	router.Init(serverEcho)

	serverEcho.Logger.Fatal(serverEcho.Start(":8080"))
}
