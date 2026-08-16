package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/example/linkhub/internal/auth"
	"github.com/example/linkhub/internal/config"
	"github.com/example/linkhub/internal/logger"
	"github.com/example/linkhub/internal/middleware"
	"github.com/example/linkhub/internal/service"
	"github.com/example/linkhub/internal/store"
)

type Server struct {
	httpServer *http.Server
	store      *store.MemoryLinkStore
	log        *logger.Logger
}

func NewServer(cfg config.Config, log *logger.Logger) (*Server, error) {
	linkStore, err := store.NewMemoryLinkStore(cfg.DataFile, log, cfg.SaveInterval)
	if err != nil {
		return nil, fmt.Errorf("init link store: %w", err)
	}

	now := func() time.Time { return time.Now().UTC() }
	linkSvc := service.NewLinkService(linkStore, cfg, now)

	linkHandler := NewLinkHandler(linkSvc, cfg.MaxBodyBytes)
	redirectHandler := NewRedirectHandler(linkSvc)
	router := NewRouter(linkHandler, redirectHandler)

	var authenticator *auth.Authenticator
	if cfg.AuthEnabled() {
		authenticator = auth.NewAuthenticator()
		authenticator.Register(cfg.AuthToken, auth.TokenInfo{Name: "default"})
		log.Info("authentication enabled")
	} else {
		log.Warn("authentication disabled")
	}

	limiter := middleware.NewRateLimiter(cfg.RateLimit, cfg.RateWindow)

	handler := chain(router.Handler(),
		middleware.RequestID,
		middleware.Recovery(log),
		middleware.Logging(log),
		middleware.Auth(authenticator),
		middleware.RateLimit(limiter),
		middleware.Timeout(cfg.RequestTimeout),
	)

	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return &Server{httpServer: httpServer, store: linkStore, log: log}, nil
}

func chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func (s *Server) Start() error {
	s.log.Info("linkhub server starting", "addr", s.httpServer.Addr)
	err := s.httpServer.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.log.Info("linkhub server shutting down")
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		return err
	}
	return s.store.Close()
}
