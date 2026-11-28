package main

import (
	"net"
	"net/http"

	"github.com/nolannguyen1212/miniraft/internal/handler"
	"github.com/nolannguyen1212/miniraft/internal/logger"
)

func main() {
	logger.Init()

	addr := ":8080"

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handler.Healthz)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Logger.Error("failed to start server", "error", err)
	}

	logger.Logger.Info("server started", "addr", addr)

	if err := http.Serve(listener, mux); err != nil {
		logger.Logger.Error("server stopped", "error", err)
	}
}
