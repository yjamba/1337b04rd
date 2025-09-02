package httptransport

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type Server struct {
	port       int
	handler    http.Handler
	httpServer *http.Server
}

func NewServer(port int, handler http.Handler) *Server {
	return &Server{port: port, handler: handler}
}

func (s *Server) Start() error {
	s.httpServer = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.port),
		Handler: s.handler,
	}
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(timeout time.Duration) error {
	if s.httpServer == nil {
		return nil
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return s.httpServer.Shutdown(shutdownCtx)
}
