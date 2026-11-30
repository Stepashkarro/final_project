package main

import (
	"log"
	"os"

	"scheduler/pkg/db"
	"scheduler/pkg/server"
)

const defaultPort = "7540"

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	err := db.Init(dbFile)
	if err != nil {
		log.Fatalf("Ошибка инициализации БД: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Ошибка закрытия БД: %v", err)
		}
	}()

	port := defaultPort
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}

	srv := server.New(port)

	log.Printf("Запуск веб-сервера на порту %s...", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Printf("Ошибка сервера: %v", err)
	}
}
