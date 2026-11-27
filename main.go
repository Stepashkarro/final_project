package main

import (
	"log"
	"os"

	"scheduler/pkg/server" // Импортируем наш пакет server
)

func main() {
	// По умолчанию используем порт 7540
	port := "7540"

	// Проверяем, не задана ли переменная окружения TODO_PORT
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}

	// Создаем сервер с помощью нашей функции
	srv := server.New(port)

	log.Printf("Запуск веб-сервера на порту %s...", port)

	// Запускаем сервер. Если произойдет ошибка (например, порт занят), программа завершится с логом.
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Ошибка сервера: %v", err)
	}
}
