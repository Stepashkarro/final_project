package main

import (
	"log"
	"os"

	"scheduler/pkg/db"
	"scheduler/pkg/server"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatalf("Ошибка инициализации БД: %v", err)
	}

	port := "7540"
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}

	srv := server.New(port)

	log.Printf("Запуск веб-сервера на порту %s...", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Ошибка сервера: %v", err)
	}
}
