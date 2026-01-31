package main

import (
	"log"
	"os"

	"final6/internal/server"
)

func main() {
	// Создаем логгер
	logger := log.New(os.Stdout, "server: ", log.LstdFlags|log.Lshortfile)
	// Создаем сервер
	srv := server.NewServer(logger)
	// Запускаем сервер
	if err := srv.Start(); err != nil {
		logger.Fatal(err)
	}
}
