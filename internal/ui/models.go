package ui

import (
	"fmt"
	"ssh-portfolio/internal/domain"
	"strings"
	"time"
	tea "github.com/charmbracelet/bubbletea"
)

// Model represents the main application model using composite pattern
type Model struct {
	// Composite models
	Navigation *NavigationModel
	Data       *DataModel
	UI         *UIModel
	Session    *SessionModel

	// Application state
	State           domain.ApplicationState
	Ready           bool
	Width           int
	Height          int
	Quitting        bool
	
	// Animation and connection state
	ConnectionScreen     *domain.ConnectionScreen
	NavigationFeedback   *domain.NavigationFeedback
	ContentLoader        *domain.ContentLoader
	MotionPreferences    *domain.MotionPreferences
	PerformanceMetrics   *domain.PerformanceMetrics
	PageTransition       *domain.PageTransition
	TypewriterEffect     *domain.TypewriterEffect
	AccessibilityInfo    *domain.AccessibilityInfo
	
	// UI components
	layoutManager *LayoutManager
	styles        *Styles
}

// NavigationModel handles navigation state and logic
type NavigationModel struct {
	CurrentPage          domain.Page
	SidebarItems         []domain.SidebarItem
	SelectedSidebarIndex int
	NavItems             []NavItem
	SelectedNavIndex     int
}

// NavItem represents a navigation item in the header
type NavItem struct {
	Page     domain.Page
	Label    string
	Hotkey   string
	Selected bool
}

// DataModel manages portfolio data and content
type DataModel struct {
	Portfolio     *domain.PortfolioData
	ContentCache  map[string]*domain.ContentSection
	LastUpdated   int64
}

// UIModel manages UI-specific state and rendering cache
type UIModel struct {
	ViewportWidth  int
	ViewportHeight int
	HeaderHeight   int
	SidebarWidth   int
	ContentWidth   int
	ContentHeight  int
	
	// Rendering cache
	HeaderView    string
	SidebarView   string
	ContentView   string
	FullView      string
	
	// Cache invalidation flags
	HeaderDirty   bool
	SidebarDirty  bool
	ContentDirty  bool
	LayoutDirty   bool
	
	// Animation state
	TypewriterIndex int
	ShowCursor      bool
}

// SessionModel manages session-specific state
type SessionModel struct {
	SessionID   string
	StartTime   int64
	LastActive  int64
	UserIP      string
	Connected   bool
	
	// Input history
	CommandHistory []string
	HistoryIndex   int
}

// NewModel creates a new composite model
func NewModel(portfolio *domain.PortfolioData) *Model {
	navItems := []NavItem{
		{Page: domain.PageAbout, Label: "About", Hotkey: "1", Selected: true},
		{Page: domain.PageExperience, Label: "Experience", Hotkey: "2", Selected: false},
		{Page: domain.PageProjects, Label: "Projects", Hotkey: "3", Selected: false},
		{Page: domain.PageContact, Label: "Contact", Hotkey: "4", Selected: false},
	}

	// Create styles and layout manager
	theme := DefaultTheme()
	styles := NewStyles(theme)
	layoutManager := NewLayoutManager(styles)

	model := &Model{
		Navigation: &NavigationModel{
			CurrentPage:          domain.PageAbout,
			SidebarItems:         generateSidebarItems(domain.PageAbout, portfolio),
			SelectedSidebarIndex: 0,
			NavItems:             navItems,
			SelectedNavIndex:     0,
		},
		Data: &DataModel{
			Portfolio:    portfolio,
			ContentCache: make(map[string]*domain.ContentSection),
			LastUpdated:  0,
		},
		UI: &UIModel{
			HeaderHeight:    3,
			SidebarWidth:    25,
			HeaderDirty:     true,
			SidebarDirty:    true,
			ContentDirty:    true,
			LayoutDirty:     true,
			TypewriterIndex: 0,
			ShowCursor:      true,
		},
		Session: &SessionModel{
			StartTime:      0,
			LastActive:     0,
			Connected:      false,
			CommandHistory: make([]string, 0),
			HistoryIndex:   -1,
		},
		// Initialize in connecting state
		State:         domain.StateConnecting,
		Ready:         false,
		Quitting:      false,
		
		// Initialize animation components
		ConnectionScreen: &domain.ConnectionScreen{
			Stage:       0,
			Progress:    0.0,
			Message:     "Establishing connection...",
			StartTime:   time.Now(),
			MinDuration: 800 * time.Millisecond,
		},
		NavigationFeedback: &domain.NavigationFeedback{
			ShowFeedback:  false,
			TransitionDir: 0,
		},
		ContentLoader: &domain.ContentLoader{
			IsLoading: false,
			Progress:  0.0,
		},
		MotionPreferences: func() *domain.MotionPreferences {
			prefs := domain.DetectMotionPreferences()
			return &prefs
		}(),
		PerformanceMetrics: &domain.PerformanceMetrics{
			SlowFrameThreshold: 66 * time.Millisecond, // 15fps
			FastFrameThreshold: 33 * time.Millisecond, // 30fps
		},
		PageTransition: &domain.PageTransition{
			Duration:  func() time.Duration {
				prefs := domain.DetectMotionPreferences()
				if prefs.ShouldUseFastTransitions() {
					return 150 * time.Millisecond // Fast transitions
				}
				return 300 * time.Millisecond // Normal transitions
			}(),
			Stage:     0,
			Active:    false,
		},
		TypewriterEffect: &domain.TypewriterEffect{
			Speed:     20 * time.Millisecond,
			Active:    false,
			Skippable: true,
		},
		AccessibilityInfo: &domain.AccessibilityInfo{
			ScreenReaderMode:   false,
			HighContrastMode:   false,
			FocusIndicatorMode: true, // Always show focus indicators
			KeyboardOnlyMode:   true, // SSH is keyboard-only by default
		},
		
		layoutManager: layoutManager,
		styles:        styles,
	}
	
	// Initialize sidebar selection
	model.updateSidebarSelection()
	
	return model
}

// Init implements the Bubbletea init interface
func (m *Model) Init() tea.Cmd {
	// Start the connection sequence
	return tea.Batch(
		tea.Tick(50*time.Millisecond, func(t time.Time) tea.Msg {
			return ConnectionMsg{Stage: 0, Message: "Establishing connection...", Progress: 0.2}
		}),
	)
}

// Update implements the Bubbletea update interface
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Update performance metrics
	m.PerformanceMetrics.UpdateFrameTime()
	
	// Handle connection state first
	if m.State == domain.StateConnecting {
		return m.updateConnectionScreen(msg)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.handleWindowResize(msg)
		return m, nil
	case tea.KeyMsg:
		return m.handleKeyInput(msg)
	case ConnectionMsg:
		return m.handleConnectionMsg(msg)
	case NavigationFeedbackMsg:
		return m.handleNavigationFeedback(msg)
	case LoadingMsg:
		return m.handleLoadingMsg(msg)
	case PageTransitionMsg:
		return m.handlePageTransition(msg)
	case TypewriterMsg:
		return m.handleTypewriter(msg)
	case TickMsg:
		return m.handleTick(msg)
	}

	return m, nil
}

// View implements the Bubbletea view interface  
func (m *Model) View() string {
	if m.Quitting {
		return "\n  👋 Thanks for visiting my portfolio!\n\n"
	}

	// Show connection screen during connecting state
	if m.State == domain.StateConnecting {
		return m.renderConnectionScreen()
	}

	// Use the layout manager to render the view
	return m.layoutManager.RenderLayout(m)
}

// handleKeyInput processes all keyboard input globally
func (m *Model) handleKeyInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var feedbackCmd tea.Cmd
	
	switch msg.String() {
	// Quit keys
	case "ctrl+c", "q":
		m.Quitting = true
		return m, tea.Quit
		
	// Horizontal navigation (top nav)
	case "left", "h":
		loadingCmd := m.navigatePrevPage()
		feedbackCmd = m.createNavigationFeedback("nav_left", -1)
		return m, tea.Batch(loadingCmd, feedbackCmd)
	case "right", "l":
		loadingCmd := m.navigateNextPage()
		feedbackCmd = m.createNavigationFeedback("nav_right", 1)
		return m, tea.Batch(loadingCmd, feedbackCmd)
		
	// Vertical navigation (sidebar)
	case "up", "k":
		m.navigatePrevSidebarItem()
		feedbackCmd = m.createNavigationFeedback("sidebar_up", 0)
	case "down", "j":
		m.navigateNextSidebarItem()
		feedbackCmd = m.createNavigationFeedback("sidebar_down", 0)
		
	// Selection
	case "enter":
		m.selectSidebarItem()
		feedbackCmd = m.createNavigationFeedback("select", 0)
		
	// Page hotkeys
	case "1":
		loadingCmd := m.navigateToPage(domain.PageAbout)
		feedbackCmd = m.createNavigationFeedback("hotkey_1", 0)
		return m, tea.Batch(loadingCmd, feedbackCmd)
	case "2":
		loadingCmd := m.navigateToPage(domain.PageExperience)
		feedbackCmd = m.createNavigationFeedback("hotkey_2", 0)
		return m, tea.Batch(loadingCmd, feedbackCmd)
	case "3":
		loadingCmd := m.navigateToPage(domain.PageProjects)
		feedbackCmd = m.createNavigationFeedback("hotkey_3", 0)
		return m, tea.Batch(loadingCmd, feedbackCmd)
	case "4":
		loadingCmd := m.navigateToPage(domain.PageContact)
		feedbackCmd = m.createNavigationFeedback("hotkey_4", 0)
		return m, tea.Batch(loadingCmd, feedbackCmd)
		
	// Motion preferences controls
	case "ctrl+m":
		// Toggle reduced motion
		m.MotionPreferences.ReducedMotion = !m.MotionPreferences.ReducedMotion
		feedbackCmd = m.createNavigationFeedback("toggle_motion", 0)
	case "ctrl+a":
		// Toggle all animations
		m.MotionPreferences.NoAnimations = !m.MotionPreferences.NoAnimations
		feedbackCmd = m.createNavigationFeedback("toggle_animations", 0)
	case "ctrl+f":
		// Toggle fast transitions
		m.MotionPreferences.FastTransitions = !m.MotionPreferences.FastTransitions
		feedbackCmd = m.createNavigationFeedback("toggle_fast", 0)
		
	// Accessibility controls
	case "ctrl+s":
		// Toggle screen reader mode
		m.AccessibilityInfo.ScreenReaderMode = !m.AccessibilityInfo.ScreenReaderMode
		feedbackCmd = m.createNavigationFeedback("toggle_screenreader", 0)
	case "ctrl+h":
		// Toggle high contrast mode
		m.AccessibilityInfo.HighContrastMode = !m.AccessibilityInfo.HighContrastMode
		m.updateThemeForAccessibility()
		feedbackCmd = m.createNavigationFeedback("toggle_contrast", 0)
		
	// Debug/Development controls
	case "ctrl+d":
		// Show performance debug info
		feedbackCmd = m.createNavigationFeedback("show_debug", 0)
	}
	
	return m, feedbackCmd
}

// Helper methods for model management

func (m *Model) handleWindowResize(msg tea.WindowSizeMsg) {
	m.Width = msg.Width
	m.Height = msg.Height
	m.layoutManager.SetDimensions(msg.Width, msg.Height)
	m.UI.ViewportWidth = msg.Width
	m.UI.ViewportHeight = msg.Height
	m.UI.ContentWidth = msg.Width - m.UI.SidebarWidth - 4
	m.UI.ContentHeight = msg.Height - m.UI.HeaderHeight - 2
	m.invalidateViews()
}

// navigateToPage changes to a specific page
func (m *Model) navigateToPage(page domain.Page) tea.Cmd {
	if page != m.Navigation.CurrentPage {
		// Skip animations if reduced motion enabled or performance is poor
		if m.MotionPreferences.ShouldSkipAnimation() || m.PerformanceMetrics.ShouldReduceAnimations() {
			return m.navigateToPageInstantly(page)
		}
		
		// Start page transition with adaptive duration
		m.PageTransition.FromPage = m.Navigation.CurrentPage
		m.PageTransition.ToPage = page
		m.PageTransition.Stage = 1 // fade_out
		m.PageTransition.StartTime = time.Now()
		m.PageTransition.Active = true
		m.PageTransition.Progress = 0.0
		
		// Adjust duration based on performance
		if m.PerformanceMetrics.IsPerformancePoor() {
			m.PageTransition.Duration = 100 * time.Millisecond // Very fast for poor performance
		} else if m.MotionPreferences.ShouldUseFastTransitions() {
			m.PageTransition.Duration = 150 * time.Millisecond // Fast transitions
		} else {
			m.PageTransition.Duration = 300 * time.Millisecond // Normal transitions
		}
		
		m.UI.ContentDirty = true
		
		// Start fade out animation
		return tea.Tick(16*time.Millisecond, func(t time.Time) tea.Msg {
			return PageTransitionMsg{
				Stage:    1,
				FromPage: m.Navigation.CurrentPage,
				ToPage:   page,
				Progress: 0.1,
			}
		})
	}
	return nil
}

func (m *Model) navigateToPageInstantly(page domain.Page) tea.Cmd {
	m.Navigation.CurrentPage = page
	
	// Update the SelectedNavIndex to match the new page
	for i, navItem := range m.Navigation.NavItems {
		if navItem.Page == page {
			m.Navigation.SelectedNavIndex = i
			break
		}
	}
	
	m.updateNavSelection()
	m.updateSidebarItems()
	m.invalidateViews()
	
	return nil
}

func (m *Model) navigatePrevPage() tea.Cmd {
	if m.Navigation.SelectedNavIndex > 0 {
		m.Navigation.SelectedNavIndex--
		page := m.Navigation.NavItems[m.Navigation.SelectedNavIndex].Page
		return m.navigateToPage(page)
	}
	return nil
}

func (m *Model) navigateNextPage() tea.Cmd {
	if m.Navigation.SelectedNavIndex < len(m.Navigation.NavItems)-1 {
		m.Navigation.SelectedNavIndex++
		page := m.Navigation.NavItems[m.Navigation.SelectedNavIndex].Page
		return m.navigateToPage(page)
	}
	return nil
}

func (m *Model) navigatePrevSidebarItem() {
	if m.Navigation.SelectedSidebarIndex > 0 {
		m.Navigation.SelectedSidebarIndex--
		m.updateSidebarSelection()
		m.UI.ContentDirty = true
	}
}

func (m *Model) navigateNextSidebarItem() {
	if m.Navigation.SelectedSidebarIndex < len(m.Navigation.SidebarItems)-1 {
		m.Navigation.SelectedSidebarIndex++
		m.updateSidebarSelection()
		m.UI.ContentDirty = true
	}
}

func (m *Model) selectSidebarItem() {
	// Update sidebar selection and content based on selection
	m.updateSidebarSelection()
	m.UI.ContentDirty = true
}


func (m *Model) updateSidebarItems() {
	m.Navigation.SidebarItems = generateSidebarItems(m.Navigation.CurrentPage, m.Data.Portfolio)
	m.Navigation.SelectedSidebarIndex = 0
	m.updateSidebarSelection() // This will set the first item as selected and mark sidebar as dirty
}

func (m *Model) updateNavSelection() {
	for i := range m.Navigation.NavItems {
		m.Navigation.NavItems[i].Selected = m.Navigation.NavItems[i].Page == m.Navigation.CurrentPage
	}
	m.UI.HeaderDirty = true
}

func (m *Model) updateSidebarSelection() {
	for i := range m.Navigation.SidebarItems {
		m.Navigation.SidebarItems[i].Selected = i == m.Navigation.SelectedSidebarIndex
	}
	m.UI.SidebarDirty = true
}

func (m *Model) invalidateViews() {
	m.UI.HeaderDirty = true
	m.UI.SidebarDirty = true
	m.UI.ContentDirty = true
	m.UI.LayoutDirty = true
}


// generateSidebarItems creates sidebar items based on current page
func generateSidebarItems(page domain.Page, portfolio *domain.PortfolioData) []domain.SidebarItem {
	switch page {
	case domain.PageAbout:
		return []domain.SidebarItem{
			{ID: "overview", Label: "Overview", Selected: false},
			{ID: "skills", Label: "Skills", Selected: false},
			{ID: "interests", Label: "Interests", Selected: false},
			{ID: "languages", Label: "Languages", Selected: false},
		}
	case domain.PageExperience:
		items := []domain.SidebarItem{
			{ID: "timeline", Label: "Timeline", Selected: false},
		}
		for _, exp := range portfolio.Experience {
			items = append(items, domain.SidebarItem{
				ID:       exp.ID,
				Label:    exp.Company,
				Selected: false,
			})
		}
		return items
	case domain.PageProjects:
		items := []domain.SidebarItem{
			{ID: "all", Label: "All Projects", Selected: false},
			{ID: "featured", Label: "Featured", Selected: false},
		}
		categories := make(map[string]bool)
		for _, proj := range portfolio.Projects {
			if !categories[proj.Category] {
				categories[proj.Category] = true
				items = append(items, domain.SidebarItem{
					ID:       proj.Category,
					Label:    proj.Category,
					Selected: false,
				})
			}
		}
		return items
	case domain.PageContact:
		return []domain.SidebarItem{
			{ID: "info", Label: "Contact Info", Selected: false},
			{ID: "social", Label: "Social Links", Selected: false},
			{ID: "availability", Label: "Availability", Selected: false},
		}
	default:
		return []domain.SidebarItem{}
	}
}

// Connection screen handlers

func (m *Model) updateConnectionScreen(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Allow early skip with Enter key after 400ms
		if msg.String() == "enter" && time.Since(m.ConnectionScreen.StartTime) > 400*time.Millisecond {
			return m.transitionToMain(), nil
		}
		// Handle quit during connection
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			m.Quitting = true
			return m, tea.Quit
		}
	case ConnectionMsg:
		m.ConnectionScreen.Stage = msg.Stage
		m.ConnectionScreen.Message = msg.Message
		m.ConnectionScreen.Progress = msg.Progress
		
		// Progress through stages
		if msg.Stage == 0 && msg.Progress >= 0.2 {
			return m, tea.Tick(200*time.Millisecond, func(t time.Time) tea.Msg {
				return ConnectionMsg{Stage: 1, Message: "Loading portfolio...", Progress: 0.6}
			})
		}
		if msg.Stage == 1 && msg.Progress >= 0.6 {
			return m, tea.Tick(400*time.Millisecond, func(t time.Time) tea.Msg {
				return ConnectionMsg{Stage: 2, Message: "Ready!", Progress: 1.0}
			})
		}
		if msg.Stage == 2 {
			// Transition to main after minimum duration
			minElapsed := time.Since(m.ConnectionScreen.StartTime) >= m.ConnectionScreen.MinDuration
			if minElapsed {
				return m.transitionToMain(), nil
			} else {
				// Wait for minimum duration
				remaining := m.ConnectionScreen.MinDuration - time.Since(m.ConnectionScreen.StartTime)
				return m, tea.Tick(remaining, func(t time.Time) tea.Msg {
					return ConnectionMsg{Stage: 2, Message: "Ready!", Progress: 1.0}
				})
			}
		}
	case tea.WindowSizeMsg:
		m.handleWindowResize(msg)
	}
	
	return m, nil
}

func (m *Model) transitionToMain() *Model {
	m.State = domain.StateRunning
	m.Ready = true
	return m
}

func (m *Model) renderConnectionScreen() string {
	if m.Width == 0 || m.Height == 0 {
		// Fallback for unknown dimensions
		return m.renderSimpleConnectionScreen()
	}
	
	// Calculate centered position
	content := m.renderConnectionBox()
	
	// Center the content vertically and horizontally
	lines := []string{}
	contentLines := []string{
		"",
		content,
		"",
	}
	
	// Add vertical padding
	verticalPadding := (m.Height - len(contentLines)) / 2
	for i := 0; i < verticalPadding; i++ {
		lines = append(lines, "")
	}
	lines = append(lines, contentLines...)
	
	return strings.Join(lines, "\n")
}

func (m *Model) renderConnectionBox() string {
	// Progress bar
	barWidth := 40
	filled := int(m.ConnectionScreen.Progress * float64(barWidth))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	
	percentage := int(m.ConnectionScreen.Progress * 100)
	
	box := fmt.Sprintf(`╭─────────────────────────────────────────────╮
│                                             │
│         Welcome to Ethan's Portfolio        │
│                                             │
│    [%s]  %d%% %s   │
│                                             │
│         %s      │
│                                             │
╰─────────────────────────────────────────────╯`, 
		bar, 
		percentage, 
		"Loading...",
		m.ConnectionScreen.Message)
	
	return box
}

func (m *Model) renderSimpleConnectionScreen() string {
	percentage := int(m.ConnectionScreen.Progress * 100)
	return fmt.Sprintf("\n\n  Welcome to Ethan's Portfolio\n\n  %s (%d%%)\n\n  %s\n\n", 
		m.ConnectionScreen.Message, 
		percentage,
		"Press Enter to skip")
}

// Animation message handlers

func (m *Model) handleConnectionMsg(msg ConnectionMsg) (tea.Model, tea.Cmd) {
	if m.State != domain.StateConnecting {
		return m, nil
	}
	return m.updateConnectionScreen(msg)
}

func (m *Model) handleNavigationFeedback(msg NavigationFeedbackMsg) (tea.Model, tea.Cmd) {
	if msg.Action == "hide" {
		m.NavigationFeedback.ShowFeedback = false
		return m, nil
	}
	
	m.NavigationFeedback.LastAction = msg.Action
	m.NavigationFeedback.TransitionDir = msg.TransitionDir
	m.NavigationFeedback.Timestamp = msg.Timestamp
	m.NavigationFeedback.ShowFeedback = true
	
	// Invalidate header for nav feedback, sidebar for sidebar feedback
	if strings.HasPrefix(msg.Action, "nav_") || strings.HasPrefix(msg.Action, "hotkey_") {
		m.UI.HeaderDirty = true
	}
	if strings.HasPrefix(msg.Action, "sidebar_") {
		m.UI.SidebarDirty = true
	}
	
	// Hide feedback after 200ms
	return m, tea.Tick(200*time.Millisecond, func(t time.Time) tea.Msg {
		return NavigationFeedbackMsg{Action: "hide"}
	})
}

func (m *Model) createNavigationFeedback(action string, direction int) tea.Cmd {
	return func() tea.Msg {
		return NavigationFeedbackMsg{
			Action:        action,
			TransitionDir: direction,
			Timestamp:     time.Now(),
		}
	}
}

func (m *Model) handleLoadingMsg(msg LoadingMsg) (tea.Model, tea.Cmd) {
	m.ContentLoader.IsLoading = msg.IsLoading
	m.ContentLoader.Progress = msg.Progress
	m.ContentLoader.Error = msg.Error
	m.UI.ContentDirty = true
	return m, nil
}

func (m *Model) handlePageTransition(msg PageTransitionMsg) (tea.Model, tea.Cmd) {
	if !m.PageTransition.Active {
		return m, nil
	}
	
	elapsed := time.Since(m.PageTransition.StartTime)
	progress := float64(elapsed) / float64(m.PageTransition.Duration)
	
	if progress > 1.0 {
		progress = 1.0
	}
	
	m.PageTransition.Progress = progress
	m.PageTransition.Stage = msg.Stage
	
	switch msg.Stage {
	case 1: // fade_out
		if progress >= 0.5 {
			// Switch to fade_in stage and update page
			m.Navigation.CurrentPage = m.PageTransition.ToPage
			
			// Update navigation
			for i, navItem := range m.Navigation.NavItems {
				if navItem.Page == m.PageTransition.ToPage {
					m.Navigation.SelectedNavIndex = i
					break
				}
			}
			
			m.updateNavSelection()
			m.updateSidebarItems()
			m.PageTransition.Stage = 2 // fade_in
			m.UI.ContentDirty = true
			
			// Continue with fade_in
			return m, tea.Tick(16*time.Millisecond, func(t time.Time) tea.Msg {
				return PageTransitionMsg{
					Stage:    2,
					FromPage: msg.FromPage,
					ToPage:   msg.ToPage,
					Progress: progress,
				}
			})
		} else {
			// Continue fade_out
			m.UI.ContentDirty = true
			return m, tea.Tick(16*time.Millisecond, func(t time.Time) tea.Msg {
				return PageTransitionMsg{
					Stage:    1,
					FromPage: msg.FromPage,
					ToPage:   msg.ToPage,
					Progress: progress,
				}
			})
		}
	case 2: // fade_in
		if progress >= 1.0 {
			// Complete transition
			m.PageTransition.Active = false
			m.PageTransition.Stage = 0
			m.UI.ContentDirty = true
			return m, nil
		} else {
			// Continue fade_in
			m.UI.ContentDirty = true
			return m, tea.Tick(16*time.Millisecond, func(t time.Time) tea.Msg {
				return PageTransitionMsg{
					Stage:    2,
					FromPage: msg.FromPage,
					ToPage:   msg.ToPage,
					Progress: progress,
				}
			})
		}
	}
	
	return m, nil
}

func (m *Model) handleTypewriter(msg TypewriterMsg) (tea.Model, tea.Cmd) {
	if msg.Complete || !m.TypewriterEffect.Active {
		m.TypewriterEffect.Active = false
		return m, nil
	}
	
	m.TypewriterEffect.CurrentIndex = msg.Index
	m.UI.ContentDirty = true
	
	if msg.Index < len(m.TypewriterEffect.Text) {
		return m, tea.Tick(m.TypewriterEffect.Speed, func(t time.Time) tea.Msg {
			return TypewriterMsg{
				Text:     m.TypewriterEffect.Text,
				Index:    msg.Index + 1,
				Target:   msg.Target,
				Complete: msg.Index+1 >= len(m.TypewriterEffect.Text),
			}
		})
	}
	
	return m, nil
}

func (m *Model) handleTick(msg TickMsg) (tea.Model, tea.Cmd) {
	// Handle animation ticks
	if m.UI.TypewriterIndex > 0 {
		return m, tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
			return TickMsg{}
		})
	}
	return m, nil
}

// updateThemeForAccessibility updates the theme based on accessibility settings
func (m *Model) updateThemeForAccessibility() {
	var theme Theme
	if m.AccessibilityInfo.HighContrastMode {
		theme = HighContrastTheme()
	} else {
		theme = DefaultTheme()
	}
	
	m.styles = NewStyles(theme)
	m.layoutManager = NewLayoutManager(m.styles)
	m.invalidateViews()
}