package morehttp

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Server struct {
	server           *http.Server
	logger           *slog.Logger
	shutdownDuration time.Duration
	isShutdown       chan bool
}

func NewServer(s *http.Server, opts ...ServerOption) *Server {
	server := &Server{
		server:           s,
		logger:           slog.Default(),
		shutdownDuration: 10 * time.Second,
		isShutdown:       make(chan bool, 1),
	}

	for _, opt := range opts {
		opt(server)
	}

	return server
}

func (s *Server) ListenAndServe(h http.Handler) error {
	s.server.Handler = h

	go func() {
		s.logger.Info("server started",
			slog.String("address", s.server.Addr),
		)

		if err := s.server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			panic(err)
		}

		s.logger.Info("server stopped",
			slog.String("address", s.server.Addr),
		)

		s.isShutdown <- true
	}()

	return s.gracefulShutdown()
}

func (s *Server) gracefulShutdown() error {
	ctx, release := context.WithTimeout(context.Background(), s.shutdownDuration)
	channel := make(chan os.Signal, 1)

	signal.Notify(channel, syscall.SIGINT, syscall.SIGTERM)

	<-channel

	defer release()

	if err := s.server.Shutdown(ctx); err != nil {
		return err
	}

	<-s.isShutdown

	s.logger.Info("server shutdown complete",
		slog.String("address", s.server.Addr),
	)

	return nil
}
