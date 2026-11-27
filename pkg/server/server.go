package server

import (
	"net/http"
)

// New создает и настраивает HTTP-сервер.
// Принимает порт в виде строки и возвращает указатель на http.Server.
func New(port string) *http.Server {
	// Создаем стандартный роутер
	mux := http.NewServeMux()

	// Раздаем статические файлы из директории web.
	// http.FileServer безопасно обрабатывает пути и защищает от выхода за пределы папки.
	fs := http.FileServer(http.Dir("web"))
	mux.Handle("/", fs)

	// Возвращаем настроенный сервер
	return &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
}
