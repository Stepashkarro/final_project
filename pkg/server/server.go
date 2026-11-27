package server

import (
	"net/http"
	"scheduler/pkg/api"
)

func New(port string) *http.Server {
	api.Init()

	fs := http.FileServer(http.Dir("web"))
	http.Handle("/", fs)

	return &http.Server{
		Addr: ":" + port,
	}
}
