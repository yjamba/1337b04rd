package httptransport

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type Server struct {
	port    int
	handler http.Handler
}

func NewServer(port int, handler http.Handler) *Server {
	return &Server{port: port, handler: handler}
}

func (s *Server) Start(ctx context.Context) error {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", s.port),
		Handler: s.handler,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	return srv.ListenAndServe()
}
