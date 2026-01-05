package main

import (
	"log"
	"github.com/TheAlok05/notesinprogress/internal/app"

)

func main() {
	server := app.New(":8080")

	log.Println("server running on :8080")
	log.Fatal(server.Start())
}
