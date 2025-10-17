package ui

import (
	"github.com/charmbracelet/lipgloss"
)

// Theme represents the application color theme
type Theme struct {
	// Primary colors
	Primary     lipgloss.Color
	Secondary   lipgloss.Color
	Accent      lipgloss.Color
	
	// UI colors
	Background  lipgloss.Color
	Surface     lipgloss.Color
	Border      lipgloss.Color
	
	// Text colors
	Text        lipgloss.Color
	TextMuted   lipgloss.Color
	TextDim     lipgloss.Color
	
	// Interactive colors
	Highlight   lipgloss.Color
	Selection   lipgloss.Color
	Focus       lipgloss.Color
	
	// Status colors
	Success     lipgloss.Color
	Warning     lipgloss.Color
	Error       lipgloss.Color
	Info        lipgloss.Color
}

// DefaultTheme returns the default terminal theme
func DefaultTheme() Theme {
	return Theme{
		// Primary colors - inspired by GitHub's terminal theme
		Primary:     lipgloss.Color("#58a6ff"),  // bright blue
		Secondary:   lipgloss.Color("#f85149"),  // bright red  
		Accent:      lipgloss.Color("#7ee787"),  // bright green
		
		// UI colors
		Background:  lipgloss.Color("#0d1117"),  // dark background
		Surface:     lipgloss.Color("#161b22"),  // slightly lighter
		Border:      lipgloss.Color("#30363d"),  // border gray
		
		// Text colors
		Text:        lipgloss.Color("#f0f6fc"),  // bright white
		TextMuted:   lipgloss.Color("#8b949e"),  // muted gray
		TextDim:     lipgloss.Color("#484f58"),  // dim gray
		
		// Interactive colors
		Highlight:   lipgloss.Color("#388bfd"),  // focused blue
		Selection:   lipgloss.Color("#1f6feb"),  // selected blue
		Focus:       lipgloss.Color("#f85149"),  // focus red
		
		// Status colors
		Success:     lipgloss.Color("#56d364"),  // success green
		Warning:     lipgloss.Color("#e3b341"),  // warning yellow
		Error:       lipgloss.Color("#f85149"),  // error red
		Info:        lipgloss.Color("#58a6ff"),  // info blue
	}
}

// HighContrastTheme returns a high contrast theme for accessibility
func HighContrastTheme() Theme {
	return Theme{
		// High contrast colors
		Primary:     lipgloss.Color("#ffffff"),  // pure white
		Secondary:   lipgloss.Color("#ff0000"),  // pure red  
		Accent:      lipgloss.Color("#00ff00"),  // pure green
		
		// UI colors
		Background:  lipgloss.Color("#000000"),  // pure black
		Surface:     lipgloss.Color("#000000"),  // pure black
		Border:      lipgloss.Color("#ffffff"),  // pure white border
		
		// Text colors
		Text:        lipgloss.Color("#ffffff"),  // pure white
		TextMuted:   lipgloss.Color("#cccccc"),  // light gray
		TextDim:     lipgloss.Color("#999999"),  // medium gray
		
		// Interactive colors
		Highlight:   lipgloss.Color("#ffff00"),  // pure yellow
		Selection:   lipgloss.Color("#ffffff"),  // pure white
		Focus:       lipgloss.Color("#ffff00"),  // pure yellow
		
		// Status colors
		Success:     lipgloss.Color("#00ff00"),  // pure green
		Warning:     lipgloss.Color("#ffff00"),  // pure yellow
		Error:       lipgloss.Color("#ff0000"),  // pure red
		Info:        lipgloss.Color("#00ffff"),  // pure cyan
	}
}

// Styles holds all the styling definitions for the application
type Styles struct {
	Theme Theme
	
	// Layout styles
	Base       lipgloss.Style
	Header     lipgloss.Style
	Sidebar    lipgloss.Style
	Content    lipgloss.Style
	
	// Navigation styles
	NavItem           lipgloss.Style
	NavItemSelected   lipgloss.Style
	NavItemFocused    lipgloss.Style
	
	// Sidebar styles
	SidebarItem       lipgloss.Style
	SidebarItemSelected lipgloss.Style
	SidebarItemFocused lipgloss.Style
	
	// Content styles
	ContentTitle      lipgloss.Style
	ContentSubtitle   lipgloss.Style
	ContentBody       lipgloss.Style
	ContentCode       lipgloss.Style
	ContentHighlight  lipgloss.Style
	
	// Component styles
	Border            lipgloss.Style
	BorderFocused     lipgloss.Style
	Badge             lipgloss.Style
	Button            lipgloss.Style
	ButtonFocused     lipgloss.Style
	
	// Text styles
	Title             lipgloss.Style
	Subtitle          lipgloss.Style
	Body              lipgloss.Style
	Muted             lipgloss.Style
	Dim               lipgloss.Style
	
	// Status styles
	Success           lipgloss.Style
	Warning           lipgloss.Style
	Error             lipgloss.Style
	Info              lipgloss.Style
	
	// Animation styles
	Cursor            lipgloss.Style
	TypewriterCursor  lipgloss.Style
	
	// Feedback styles
	NavigationFeedback lipgloss.Style
	ProgressBar        lipgloss.Style
	ProgressFilled     lipgloss.Style
	LoadingSpinner     lipgloss.Style
}

// NewStyles creates a new Styles instance with the given theme
func NewStyles(theme Theme) *Styles {
	s := &Styles{
		Theme: theme,
	}
	
	// Base styles
	s.Base = lipgloss.NewStyle().
		Foreground(theme.Text).
		Background(theme.Background)
	
	// Layout styles
	s.Header = lipgloss.NewStyle().
		Width(100).
		Height(3).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		BorderForeground(theme.Border).
		Background(theme.Surface).
		Padding(0, 1)
	
	s.Sidebar = lipgloss.NewStyle().
		Width(25).
		BorderStyle(lipgloss.NormalBorder()).
		BorderRight(true).
		BorderForeground(theme.Border).
		Background(theme.Surface).
		Padding(1, 1)
	
	s.Content = lipgloss.NewStyle().
		Background(theme.Background).
		Padding(1, 2)
	
	// Navigation styles
	s.NavItem = lipgloss.NewStyle().
		Foreground(theme.TextMuted).
		Padding(0, 2).
		Margin(0, 1)
	
	s.NavItemSelected = s.NavItem.Copy().
		Foreground(theme.Primary).
		Bold(true)
	
	s.NavItemFocused = s.NavItemSelected.Copy().
		Background(theme.Selection).
		Foreground(theme.Text)
	
	// Sidebar styles
	s.SidebarItem = lipgloss.NewStyle().
		Foreground(theme.TextMuted).
		Padding(0, 1).
		Margin(0, 0, 1, 0).
		Width(23)
	
	s.SidebarItemSelected = s.SidebarItem.Copy().
		Foreground(theme.Primary).
		Bold(true)
	
	s.SidebarItemFocused = s.SidebarItemSelected.Copy().
		Background(theme.Selection).
		Foreground(theme.Text)
	
	// Content styles
	s.ContentTitle = lipgloss.NewStyle().
		Foreground(theme.Primary).
		Bold(true).
		Margin(0, 0, 1, 0)
	
	s.ContentSubtitle = lipgloss.NewStyle().
		Foreground(theme.Accent).
		Bold(true).
		Margin(0, 0, 1, 0)
	
	s.ContentBody = lipgloss.NewStyle().
		Foreground(theme.Text).
		Margin(0, 0, 1, 0)
	
	s.ContentCode = lipgloss.NewStyle().
		Foreground(theme.Accent).
		Background(theme.Surface).
		Padding(0, 1).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(theme.Border)
	
	s.ContentHighlight = lipgloss.NewStyle().
		Foreground(theme.Highlight).
		Bold(true)
	
	// Component styles
	s.Border = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(theme.Border)
	
	s.BorderFocused = s.Border.Copy().
		BorderForeground(theme.Focus)
	
	s.Badge = lipgloss.NewStyle().
		Foreground(theme.Background).
		Background(theme.Primary).
		Padding(0, 1).
		Bold(true)
	
	s.Button = lipgloss.NewStyle().
		Foreground(theme.Text).
		Background(theme.Surface).
		Padding(0, 2).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(theme.Border)
	
	s.ButtonFocused = s.Button.Copy().
		Background(theme.Primary).
		BorderForeground(theme.Primary)
	
	// Text styles
	s.Title = lipgloss.NewStyle().
		Foreground(theme.Primary).
		Bold(true).
		Margin(0, 0, 1, 0)
	
	s.Subtitle = lipgloss.NewStyle().
		Foreground(theme.Accent).
		Bold(true)
	
	s.Body = lipgloss.NewStyle().
		Foreground(theme.Text)
	
	s.Muted = lipgloss.NewStyle().
		Foreground(theme.TextMuted)
	
	s.Dim = lipgloss.NewStyle().
		Foreground(theme.TextDim)
	
	// Status styles
	s.Success = lipgloss.NewStyle().
		Foreground(theme.Success).
		Bold(true)
	
	s.Warning = lipgloss.NewStyle().
		Foreground(theme.Warning).
		Bold(true)
	
	s.Error = lipgloss.NewStyle().
		Foreground(theme.Error).
		Bold(true)
	
	s.Info = lipgloss.NewStyle().
		Foreground(theme.Info).
		Bold(true)
	
	// Animation styles
	s.Cursor = lipgloss.NewStyle().
		Foreground(theme.Primary).
		Blink(true)
	
	s.TypewriterCursor = lipgloss.NewStyle().
		Foreground(theme.Primary).
		Background(theme.Primary)
	
	// Feedback styles
	s.NavigationFeedback = lipgloss.NewStyle().
		Foreground(theme.Success).
		Bold(true).
		Blink(true)
	
	s.ProgressBar = lipgloss.NewStyle().
		Foreground(theme.TextDim).
		Background(theme.Surface)
	
	s.ProgressFilled = lipgloss.NewStyle().
		Foreground(theme.Primary).
		Background(theme.Primary)
	
	s.LoadingSpinner = lipgloss.NewStyle().
		Foreground(theme.Primary).
		Bold(true)
	
	return s
}

// GetFocusStyle removed - no longer using focus areas

// Old focus-based rendering methods removed - using LayoutManager instead

