package domain

import "time"

// Page represents a main navigation page
type Page int

const (
	PageAbout Page = iota
	PageExperience
	PageProjects
	PageContact
)

func (p Page) String() string {
	switch p {
	case PageAbout:
		return "About"
	case PageExperience:
		return "Experience"
	case PageProjects:
		return "Projects" 
	case PageContact:
		return "Contact"
	default:
		return "Unknown"
	}
}

// FocusArea enum removed - using global navigation instead

// Profile represents the user's profile information
type Profile struct {
	Name        string    `json:"name"`
	Title       string    `json:"title"`
	Email       string    `json:"email"`
	Location    string    `json:"location"`
	Bio         string    `json:"bio"`
	Skills      []string  `json:"skills"`
	Interests   []string  `json:"interests"`
	Languages   []string  `json:"languages"`
	Certifications []string `json:"certifications"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Experience represents work experience
type Experience struct {
	ID          string    `json:"id"`
	Company     string    `json:"company"`
	Position    string    `json:"position"`
	Location    string    `json:"location"`
	StartDate   time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	Current     bool      `json:"current"`
	Description string    `json:"description"`
	Achievements []string `json:"achievements"`
	Technologies []string `json:"technologies"`
}

// Project represents a project
type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	LongDescription string `json:"long_description"`
	Technologies []string `json:"technologies"`
	GitHubURL   string    `json:"github_url,omitempty"`
	LiveURL     string    `json:"live_url,omitempty"`
	Status      string    `json:"status"` // "active", "completed", "archived"
	StartDate   time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	Highlights  []string  `json:"highlights"`
	Category    string    `json:"category"` // "web", "mobile", "cli", "library", etc.
}

// Contact represents contact information and social links
type Contact struct {
	Email       string            `json:"email"`
	Phone       string            `json:"phone,omitempty"`
	Location    string            `json:"location"`
	Website     string            `json:"website,omitempty"`
	SocialLinks map[string]string `json:"social_links"` // platform -> url
	PreferredContact string       `json:"preferred_contact"`
	Availability string           `json:"availability"`
}

// PortfolioData aggregates all portfolio information
type PortfolioData struct {
	Profile     Profile      `json:"profile"`
	Experience  []Experience `json:"experience"`
	Projects    []Project    `json:"projects"`
	Contact     Contact      `json:"contact"`
	LastUpdated time.Time    `json:"last_updated"`
}

// SidebarItem represents an item in the sidebar navigation
type SidebarItem struct {
	ID       string
	Label    string
	Selected bool
}

// ContentSection represents a section of content to display
type ContentSection struct {
	Title   string
	Content string
	Data    interface{} // Flexible data field for different content types
}

// ApplicationState represents the overall application state
type ApplicationState int

const (
	StateConnecting ApplicationState = iota
	StateLoading
	StateReady
	StateRunning
	StateQuitting
)

// ConnectionScreen represents the initial connection progress screen
type ConnectionScreen struct {
	Stage       int           // 0=connecting, 1=loading, 2=ready
	Progress    float64       // 0.0 to 1.0
	Message     string
	StartTime   time.Time
	MinDuration time.Duration // Ensure screen shows for at least 800ms
}

// NavigationFeedback tracks user navigation actions for visual feedback
type NavigationFeedback struct {
	LastAction    string
	Timestamp     time.Time
	ShowFeedback  bool
	ActiveItem    int
	TransitionDir int // -1=left, 1=right, 0=none
}

// ContentLoader manages loading states for content areas
type ContentLoader struct {
	IsLoading bool
	Progress  float64
	Content   string
	Error     error
}

// MotionPreferences manages user motion and animation preferences
type MotionPreferences struct {
	ReducedMotion   bool
	NoAnimations    bool
	FastTransitions bool
}

// DetectMotionPreferences detects user motion preferences from environment
func DetectMotionPreferences() MotionPreferences {
	// Check environment variables for motion preferences
	// SSH connections default to reduced motion for performance
	return MotionPreferences{
		ReducedMotion:   true, // Conservative default for SSH
		NoAnimations:    false,
		FastTransitions: true,
	}
}

// UpdateMotionPreferences allows runtime updates to motion preferences
func (mp *MotionPreferences) UpdateMotionPreferences(reducedMotion, noAnimations, fastTransitions bool) {
	mp.ReducedMotion = reducedMotion
	mp.NoAnimations = noAnimations
	mp.FastTransitions = fastTransitions
}

// ShouldSkipAnimation returns true if animations should be skipped
func (mp *MotionPreferences) ShouldSkipAnimation() bool {
	return mp.NoAnimations || mp.ReducedMotion
}

// ShouldUseFastTransitions returns true if transitions should be sped up
func (mp *MotionPreferences) ShouldUseFastTransitions() bool {
	return mp.FastTransitions || mp.ReducedMotion
}

// PerformanceMetrics tracks animation and rendering performance
type PerformanceMetrics struct {
	FrameTime     time.Duration
	MemoryUsage   uint64
	RenderTime    time.Duration
	SkippedFrames int
	LastFrameTime time.Time
	FrameCount    int64
	
	// Performance thresholds
	SlowFrameThreshold time.Duration // >66ms (15fps)
	FastFrameThreshold time.Duration // <33ms (30fps)
}

// UpdateFrameTime updates frame timing metrics
func (pm *PerformanceMetrics) UpdateFrameTime() {
	now := time.Now()
	if !pm.LastFrameTime.IsZero() {
		pm.FrameTime = now.Sub(pm.LastFrameTime)
	}
	pm.LastFrameTime = now
	pm.FrameCount++
}

// IsPerformancePoor returns true if performance is below acceptable levels
func (pm *PerformanceMetrics) IsPerformancePoor() bool {
	return pm.FrameTime > pm.SlowFrameThreshold
}

// IsPerformanceGood returns true if performance is good
func (pm *PerformanceMetrics) IsPerformanceGood() bool {
	return pm.FrameTime < pm.FastFrameThreshold
}

// ShouldReduceAnimations returns true if animations should be reduced for performance
func (pm *PerformanceMetrics) ShouldReduceAnimations() bool {
	return pm.IsPerformancePoor()
}

// AccessibilityInfo tracks accessibility state and features
type AccessibilityInfo struct {
	ScreenReaderMode    bool
	HighContrastMode    bool
	FocusIndicatorMode  bool
	KeyboardOnlyMode    bool
}

// PageTransition manages smooth transitions between pages
type PageTransition struct {
	FromPage     Page
	ToPage       Page
	Stage        int // 0=stable, 1=fading_out, 2=fading_in, 3=complete
	Duration     time.Duration
	StartTime    time.Time
	Progress     float64 // 0.0 to 1.0
	Active       bool
}

// TypewriterEffect manages refined typewriter animations
type TypewriterEffect struct {
	Text         string
	CurrentIndex int
	Speed        time.Duration // Fixed 20ms per character
	Active       bool
	Skippable    bool // Always true
	Target       string // "header", "content", etc.
}

// SkillDisplay represents a skill with visual progress indicator
type SkillDisplay struct {
	Name     string
	Level    float64 // 0.0 to 1.0
	ShowBar  bool
}