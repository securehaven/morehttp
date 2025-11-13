package morehttp

import (
	"log/slog"
	"time"
)

type ServerOption func(s *Server)

func WithServerLogger(l *slog.Logger) ServerOption {
	return func(s *Server) {
		s.logger = l
	}
}

// Default is set to 10 seconds
func WithServerShutdownTimeout(d time.Duration) ServerOption {
	return func(s *Server) {
		s.shutdownDuration = d
	}
}
