package server

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"ssh-portfolio/internal/config"
	"ssh-portfolio/internal/data"
	"ssh-portfolio/internal/middleware"
	"ssh-portfolio/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
)

// Server represents the SSH portfolio server
type Server struct {
	config   *config.Config
	sshServer *ssh.Server
	listener net.Listener
}

// New creates a new SSH portfolio server
func New(cfg *config.Config) (*Server, error) {
	s := &Server{
		config: cfg,
	}

	// Create SSH server with Wish middleware
	sshServer, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(cfg.Server.Host, cfg.Server.Port)),
		wish.WithHostKeyPath(cfg.SSH.HostKeyPath),
		wish.WithMiddleware(
			middleware.RateLimitMiddleware(cfg),
			middleware.SessionMiddleware(cfg),
			middleware.SecurityHeadersMiddleware(),
			bubbletea.Middleware(s.teaHandler),
			logging.Middleware(),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create SSH server: %w", err)
	}

	s.sshServer = sshServer
	return s, nil
}

// Start starts the SSH server
func (s *Server) Start(ctx context.Context) error {
	log.Printf("Starting SSH server on %s:%s", s.config.Server.Host, s.config.Server.Port)
	
	// Start server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		errChan <- s.sshServer.ListenAndServe()
	}()

	// Wait for context cancellation or server error
	select {
	case <-ctx.Done():
		log.Println("Context cancelled, shutting down server...")
		return s.sshServer.Shutdown(ctx)
	case err := <-errChan:
		if err != nil {
			return fmt.Errorf("SSH server error: %w", err)
		}
		return nil
	}
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down SSH server...")
	return s.sshServer.Shutdown(ctx)
}

// teaHandler creates a new Bubbletea program for each SSH session
func (s *Server) teaHandler(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	// Get client information
	clientIP := sess.RemoteAddr().String()
	user := sess.User()
	
	log.Printf("New SSH session from %s (user: %s)", clientIP, user)

	// Load portfolio data
	portfolio := data.LoadSamplePortfolio()
	
	// Create the main UI model
	model := ui.NewModel(portfolio)
	
	// Set session information
	model.Session.SessionID = generateSessionID()
	model.Session.UserIP = clientIP
	model.Session.StartTime = time.Now().Unix()
	model.Session.LastActive = time.Now().Unix()
	model.Session.Connected = true
	
	// Mark as ready
	model.Ready = true

	// Configure tea program options
	opts := []tea.ProgramOption{
		tea.WithAltScreen(),       // Use alternate screen buffer
		tea.WithMouseCellMotion(), // Enable mouse support
	}

	return model, opts
}

// generateSessionID generates a unique session ID
func generateSessionID() string {
	return fmt.Sprintf("session_%d", time.Now().UnixNano())
}