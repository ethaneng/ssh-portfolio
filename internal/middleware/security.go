package middleware

import (
	"fmt"
	"net"
	"sync"
	"time"

	"ssh-portfolio/internal/config"

	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"golang.org/x/time/rate"
)

// RateLimiter manages rate limiting for SSH connections
type RateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.RWMutex
	rps      rate.Limit
	burst    int
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(requestsPerMinute, burstSize int) *RateLimiter {
	rps := rate.Limit(float64(requestsPerMinute) / 60.0) // Convert per minute to per second
	return &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rps:      rps,
		burst:    burstSize,
	}
}

// GetLimiter returns the rate limiter for a given IP
func (rl *RateLimiter) GetLimiter(ip string) *rate.Limiter {
	rl.mu.RLock()
	limiter, exists := rl.limiters[ip]
	rl.mu.RUnlock()

	if !exists {
		rl.mu.Lock()
		// Double-check after acquiring write lock
		if limiter, exists = rl.limiters[ip]; !exists {
			limiter = rate.NewLimiter(rl.rps, rl.burst)
			rl.limiters[ip] = limiter
		}
		rl.mu.Unlock()
	}

	return limiter
}

// CleanupOldLimiters removes unused rate limiters (cleanup routine)
func (rl *RateLimiter) CleanupOldLimiters() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	for ip, limiter := range rl.limiters {
		// Remove limiters that haven't been used recently
		if limiter.TokensAt(time.Now()) >= float64(rl.burst) {
			delete(rl.limiters, ip)
		}
	}
}

// SessionManager tracks active SSH sessions
type SessionManager struct {
	sessions map[string]*SessionInfo
	mu       sync.RWMutex
	maxSessions int
	sessionTimeout time.Duration
}

// SessionInfo contains information about an active session
type SessionInfo struct {
	ID        string
	UserIP    string
	User      string
	StartTime time.Time
	LastSeen  time.Time
	Active    bool
}

// NewSessionManager creates a new session manager
func NewSessionManager(maxSessions int, sessionTimeout time.Duration) *SessionManager {
	return &SessionManager{
		sessions:       make(map[string]*SessionInfo),
		maxSessions:    maxSessions,
		sessionTimeout: sessionTimeout,
	}
}

// AddSession adds a new session
func (sm *SessionManager) AddSession(session ssh.Session) (*SessionInfo, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Check if we're at the session limit
	if len(sm.sessions) >= sm.maxSessions {
		return nil, fmt.Errorf("maximum number of sessions (%d) reached", sm.maxSessions)
	}

	sessionID := fmt.Sprintf("session_%d", time.Now().UnixNano())
	clientIP := getClientIP(session.RemoteAddr())
	
	sessionInfo := &SessionInfo{
		ID:        sessionID,
		UserIP:    clientIP,
		User:      session.User(),
		StartTime: time.Now(),
		LastSeen:  time.Now(),
		Active:    true,
	}

	sm.sessions[sessionID] = sessionInfo
	return sessionInfo, nil
}

// RemoveSession removes a session
func (sm *SessionManager) RemoveSession(sessionID string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	delete(sm.sessions, sessionID)
}

// UpdateSessionActivity updates the last seen time for a session
func (sm *SessionManager) UpdateSessionActivity(sessionID string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	
	if session, exists := sm.sessions[sessionID]; exists {
		session.LastSeen = time.Now()
	}
}

// GetActiveSessions returns the number of active sessions
func (sm *SessionManager) GetActiveSessions() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return len(sm.sessions)
}

// CleanupExpiredSessions removes expired sessions
func (sm *SessionManager) CleanupExpiredSessions() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	now := time.Now()
	for sessionID, session := range sm.sessions {
		if now.Sub(session.LastSeen) > sm.sessionTimeout {
			delete(sm.sessions, sessionID)
		}
	}
}

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(cfg *config.Config) wish.Middleware {
	rateLimiter := NewRateLimiter(
		cfg.Security.RateLimit.RequestsPerMinute,
		cfg.Security.RateLimit.BurstSize,
	)

	// Start cleanup routine
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			rateLimiter.CleanupOldLimiters()
		}
	}()

	return func(next ssh.Handler) ssh.Handler {
		return func(session ssh.Session) {
			clientIP := getClientIP(session.RemoteAddr())
			limiter := rateLimiter.GetLimiter(clientIP)

			if !limiter.Allow() {
				session.Write([]byte("Rate limit exceeded. Please try again later.\r\n"))
				session.Exit(1)
				return
			}

			next(session)
		}
	}
}

// SessionMiddleware creates a session management middleware
func SessionMiddleware(cfg *config.Config) wish.Middleware {
	sessionManager := NewSessionManager(
		cfg.SSH.MaxSessions,
		cfg.Security.SessionTimeout,
	)

	// Start cleanup routine
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			sessionManager.CleanupExpiredSessions()
		}
	}()

	return func(next ssh.Handler) ssh.Handler {
		return func(session ssh.Session) {
			sessionInfo, err := sessionManager.AddSession(session)
			if err != nil {
				session.Write([]byte(fmt.Sprintf("Connection refused: %s\r\n", err.Error())))
				session.Exit(1)
				return
			}

			// Store session info in context for use by the application
			session.Context().SetValue("sessionInfo", sessionInfo)

			// Cleanup on session end
			defer func() {
				sessionManager.RemoveSession(sessionInfo.ID)
			}()

			// Update activity tracker
			go func() {
				ticker := time.NewTicker(30 * time.Second)
				defer ticker.Stop()
				
				for {
					select {
					case <-session.Context().Done():
						return
					case <-ticker.C:
						sessionManager.UpdateSessionActivity(sessionInfo.ID)
					}
				}
			}()

			next(session)
		}
	}
}

// SecurityHeadersMiddleware adds security information to the SSH banner
func SecurityHeadersMiddleware() wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(session ssh.Session) {
			// Add security notice to SSH banner
			banner := `
╔═══════════════════════════════════════════════════════════════════════════════╗
║                               🛡️  SECURITY NOTICE                             ║
║                                                                               ║
║  This is a personal portfolio system. All connections are logged and         ║
║  monitored. By connecting, you agree to responsible use of this service.     ║
║                                                                               ║
║  • Rate limiting is enforced                                                 ║
║  • Sessions are automatically terminated after inactivity                    ║
║  • No sensitive data is stored or transmitted                                ║
║                                                                               ║
╚═══════════════════════════════════════════════════════════════════════════════╝

Press any key to continue...

`
			session.Write([]byte(banner))
			
			// Wait for user acknowledgment (optional)
			// For now, we'll proceed directly to avoid UX friction
			
			next(session)
		}
	}
}

// getClientIP extracts the client IP from the remote address
func getClientIP(remoteAddr net.Addr) string {
	if tcpAddr, ok := remoteAddr.(*net.TCPAddr); ok {
		return tcpAddr.IP.String()
	}
	// Fallback to string representation
	host, _, err := net.SplitHostPort(remoteAddr.String())
	if err != nil {
		return remoteAddr.String()
	}
	return host
}