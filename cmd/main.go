package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "server ", log.LstdFlags)
	serv := server.CreateServer(logger)
	err := serv.HTTPServer.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
