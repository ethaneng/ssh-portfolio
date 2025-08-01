package ui

import (
	"strings"
	"ssh-portfolio/internal/domain"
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
	
	return s
}

// GetFocusStyle returns the appropriate style based on focus state
func (s *Styles) GetFocusStyle(area domain.FocusArea, currentFocus domain.FocusArea, baseStyle, focusedStyle lipgloss.Style) lipgloss.Style {
	if area == currentFocus {
		return focusedStyle
	}
	return baseStyle
}

// GetBorderStyle returns border style based on focus
func (s *Styles) GetBorderStyle(focused bool) lipgloss.Style {
	if focused {
		return s.BorderFocused
	}
	return s.Border
}

// Layout helper methods

// RenderHeader renders the header with navigation items
func (s *Styles) RenderHeader(navItems []NavItem, focusArea domain.FocusArea, width int) string {
	headerStyle := s.Header.Copy().Width(width)
	
	if focusArea == domain.FocusHeader {
		headerStyle = headerStyle.BorderForeground(s.Theme.Focus)
	}
	
	var items []string
	for _, item := range navItems {
		var style lipgloss.Style
		if item.Selected && focusArea == domain.FocusHeader {
			style = s.NavItemFocused
		} else if item.Selected {
			style = s.NavItemSelected
		} else {
			style = s.NavItem
		}
		
		itemText := item.Label
		if item.Hotkey != "" {
			itemText = item.Hotkey + ". " + item.Label
		}
		
		items = append(items, style.Render(itemText))
	}
	
	content := lipgloss.JoinHorizontal(lipgloss.Left, items...)
	
	// Add help text on the right
	helpText := s.Muted.Render("Tab: Navigate • hjkl/arrows: Move • q: Quit")
	
	// Calculate spacing
	availableWidth := width - lipgloss.Width(content) - lipgloss.Width(helpText) - 4
	if availableWidth < 0 {
		availableWidth = 0
	}
	
	headerContent := lipgloss.JoinHorizontal(
		lipgloss.Left,
		content,
		strings.Repeat(" ", availableWidth),
		helpText,
	)
	
	return headerStyle.Render(headerContent)
}

// RenderSidebar renders the sidebar with items
func (s *Styles) RenderSidebar(items []domain.SidebarItem, focusArea domain.FocusArea, height int) string {
	sidebarStyle := s.Sidebar.Copy().Height(height)
	
	if focusArea == domain.FocusSidebar {
		sidebarStyle = sidebarStyle.BorderForeground(s.Theme.Focus)
	}
	
	var renderedItems []string
	for _, item := range items {
		var style lipgloss.Style
		if item.Selected && focusArea == domain.FocusSidebar {
			style = s.SidebarItemFocused
		} else if item.Selected {
			style = s.SidebarItemSelected
		} else {
			style = s.SidebarItem
		}
		
		prefix := "  "
		if item.Selected && focusArea == domain.FocusSidebar {
			prefix = "▶ "
		} else if item.Selected {
			prefix = "• "
		}
		
		renderedItems = append(renderedItems, style.Render(prefix+item.Label))
	}
	
	content := lipgloss.JoinVertical(lipgloss.Left, renderedItems...)
	return sidebarStyle.Render(content)
}

// RenderContent renders the main content area
func (s *Styles) RenderContent(content string, focusArea domain.FocusArea, width, height int) string {
	contentStyle := s.Content.Copy().Width(width).Height(height)
	
	if focusArea == domain.FocusContent {
		contentStyle = contentStyle.
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(s.Theme.Focus)
	}
	
	return contentStyle.Render(content)
}

