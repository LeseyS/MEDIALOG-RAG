package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

type Config struct {
	Port         string        `default:"8080" envconfig:"HTTP_PORT"`
	ReadTimeout  time.Duration `default:"20s"  envconfig:"HTTP_READ_TIMEOUT"`
	WriteTimeout time.Duration `default:"90s"  envconfig:"HTTP_WRITE_TIMEOUT"`
}

type Server struct {
	server *http.Server
	notify chan error
}

func New(ctx context.Context, handler http.Handler, c Config) (*Server, error) {
	address := net.JoinHostPort("", c.Port)

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(ctx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", address, err)
	}

	httpServer := &http.Server{
		Handler:      handler,
		ReadTimeout:  c.ReadTimeout,
		WriteTimeout: c.WriteTimeout,
		Addr:         address,
	}

	s := &Server{
		server: httpServer,
		notify: make(chan error, 1),
	}

	go s.start(listener)

	log.Info().Msg("http server: started on port: " + c.Port)

	return s, nil
}

func (s *Server) start(listener net.Listener) {
	defer close(s.notify)

	err := s.server.Serve(listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.notify <- fmt.Errorf("serve: %w", err)
	}
}

func (s *Server) Notify() <-chan error {
	return s.notify
}

func (s *Server) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	err := s.server.Shutdown(ctx)
	if err != nil {
		log.Error().Err(err).Msg("http server: s.server.Shutdown")
	}

	log.Info().Msg("http server: closed")
}
