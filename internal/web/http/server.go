package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"mlb-led-scoreboard/internal/logger"
	"mlb-led-scoreboard/internal/web/ws"
)

// Server wraps the HTTP server for the web interface / emulation.
type Server struct {
	mux    *http.ServeMux
	server *http.Server
	log    *logger.Logger
}

// NewServer constructs a new HTTP server on the given port.
func NewServer(port int, log *logger.Logger) *Server {
	mux := http.NewServeMux()

	if log == nil {
		log = logger.NewDefault().WithComponent("web-server")
	} else {
		log = log.WithComponent("web-server")
	}

	// Root handler
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("MLB Scoreboard Web Interface\n\nWebSocket Frame Stream: /api/emulation/frames\n"))
	})

	// Register WebSocket frame stream endpoint
	mux.HandleFunc("/api/emulation/frames", ws.NewFramesStreamHandler(log))

	return &Server{
		mux: mux,
		log: log,
		server: &http.Server{
			Addr:              fmt.Sprintf(":%d", port),
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
			IdleTimeout:       120 * time.Second,
		},
	}
}

// Start begins serving in a goroutine.
func (s *Server) Start() error {
	s.log.Info("Starting web server on %s", s.server.Addr)
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.log.Error("Web server error: %v", err)
		}
	}()
	s.log.Info("Web server started successfully")
	s.log.Info("WebSocket frame stream available at: ws://localhost%s/api/emulation/frames", s.server.Addr)
	return nil
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	s.log.Info("Shutting down web server...")
	if err := s.server.Shutdown(ctx); err != nil {
		s.log.Error("Error during server shutdown: %v", err)
		return err
	}
	s.log.Info("Web server stopped")
	return nil
}
