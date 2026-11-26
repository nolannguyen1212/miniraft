package main

import (
	"net/http"

	"github.com/nolannguyen1212/raftkv/internal/handler"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", handler.Healthz)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}
}
