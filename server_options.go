package morehttp

import (
	"log/slog"
)

type ServerOption func(s *Server)

func WithServerLogger(l *slog.Logger) ServerOption {
	return func(s *Server) {
		s.logger = l
	}
}
