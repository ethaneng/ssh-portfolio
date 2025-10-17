package ui

import (
	"fmt"
	"ssh-portfolio/internal/domain"
	"strings"
	"time"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// LayoutManager handles the 3-panel layout rendering
type LayoutManager struct {
	styles  *Styles
	width   int
	height  int
	
	// Panel dimensions
	headerHeight  int
	sidebarWidth  int
	contentWidth  int
	contentHeight int
}

// NewLayoutManager creates a new layout manager
func NewLayoutManager(styles *Styles) *LayoutManager {
	return &LayoutManager{
		styles:       styles,
		headerHeight: 3,
		sidebarWidth: 25,
	}
}

// SetDimensions updates the layout dimensions
func (lm *LayoutManager) SetDimensions(width, height int) {
	lm.width = width
	lm.height = height
	lm.contentWidth = width - lm.sidebarWidth - 2  // Account for borders
	lm.contentHeight = height - lm.headerHeight - 1 // Account for header
	
	if lm.contentWidth < 0 {
		lm.contentWidth = 0
	}
	if lm.contentHeight < 0 {
		lm.contentHeight = 0
	}
}

// RenderLayout renders the complete 3-panel layout
func (lm *LayoutManager) RenderLayout(m *Model) string {
	if !m.Ready {
		return lm.renderLoadingScreen()
	}
	
	// Update cached views if needed
	lm.updateCachedViews(m)
	
	// Render header
	header := lm.renderHeader(m)
	
	// Render main area (sidebar + content)
	mainArea := lm.renderMainArea(m)
	
	// Combine header and main area
	return lipgloss.JoinVertical(lipgloss.Left, header, mainArea)
}

// renderLoadingScreen renders the initial loading screen
func (lm *LayoutManager) renderLoadingScreen() string {
	content := lm.styles.Title.Render("🚀 Loading Portfolio...")
	
	// Center the content
	return lipgloss.Place(
		lm.width, lm.height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}

// renderHeader renders the top navigation header
func (lm *LayoutManager) renderHeader(m *Model) string {
	if !m.UI.HeaderDirty && m.UI.HeaderView != "" {
		return m.UI.HeaderView
	}
	
	headerStyle := lm.styles.Header.Copy().Width(lm.width)
	
	// Render navigation items
	var navItems []string
	for i, item := range m.Navigation.NavItems {
		var style lipgloss.Style
		
		// Determine style based on selection
		if item.Selected {
			style = lm.styles.NavItemSelected
		} else {
			style = lm.styles.NavItem
		}
		
		// Add selection indicator for currently selected nav item
		prefix := ""
		if i == m.Navigation.SelectedNavIndex {
			prefix = "▶ "
			// Add navigation feedback visual enhancement
			if m.NavigationFeedback.ShowFeedback && (strings.HasPrefix(m.NavigationFeedback.LastAction, "nav_") || strings.HasPrefix(m.NavigationFeedback.LastAction, "hotkey_")) {
				style = lm.styles.NavigationFeedback
			}
		}
		
		itemText := prefix + item.Hotkey + ". " + item.Label
		navItems = append(navItems, style.Render(itemText))
	}
	
	// Join navigation items
	navContent := lipgloss.JoinHorizontal(lipgloss.Left, navItems...)
	
	// Add help text on the right
	helpText := lm.styles.Muted.Render("h/l or ←/→: Pages • j/k or ↑/↓: Items • 1-4: Quick Nav • Ctrl+M: Motion • q: Quit")
	
	// Calculate spacing to right-align help text
	usedWidth := lipgloss.Width(navContent) + lipgloss.Width(helpText)
	availableWidth := lm.width - usedWidth - 4 // Account for padding
	if availableWidth < 0 {
		availableWidth = 1
	}
	
	headerContent := lipgloss.JoinHorizontal(
		lipgloss.Left,
		navContent,
		strings.Repeat(" ", availableWidth),
		helpText,
	)
	
	// Cache the rendered header
	m.UI.HeaderView = headerStyle.Render(headerContent)
	m.UI.HeaderDirty = false
	
	return m.UI.HeaderView
}

// renderMainArea renders the sidebar and content area
func (lm *LayoutManager) renderMainArea(m *Model) string {
	sidebar := lm.renderSidebar(m)
	content := lm.renderContent(m)
	
	return lipgloss.JoinHorizontal(lipgloss.Left, sidebar, content)
}

// renderSidebar renders the left sidebar navigation
func (lm *LayoutManager) renderSidebar(m *Model) string {
	if !m.UI.SidebarDirty && m.UI.SidebarView != "" {
		return m.UI.SidebarView
	}
	
	sidebarStyle := lm.styles.Sidebar.Copy().
		Width(lm.sidebarWidth).
		Height(lm.contentHeight)
	
	// Render sidebar items
	var items []string
	for i, item := range m.Navigation.SidebarItems {
		var style lipgloss.Style
		
		// Determine style based on selection
		if item.Selected {
			style = lm.styles.SidebarItemSelected
		} else {
			style = lm.styles.SidebarItem
		}
		
		// Add selection indicator
		prefix := "  "
		if i == m.Navigation.SelectedSidebarIndex {
			prefix = "▶ "
			// Add sidebar navigation feedback
			if m.NavigationFeedback.ShowFeedback && strings.HasPrefix(m.NavigationFeedback.LastAction, "sidebar_") {
				style = lm.styles.NavigationFeedback
			}
		} else if item.Selected {
			prefix = "• "
		}
		
		itemText := prefix + item.Label
		items = append(items, style.Render(itemText))
	}
	
	// Add some spacing between items for readability
	if len(items) > 0 {
		content := lipgloss.JoinVertical(lipgloss.Left, items...)
		m.UI.SidebarView = sidebarStyle.Render(content)
	} else {
		m.UI.SidebarView = sidebarStyle.Render("")
	}
	
	m.UI.SidebarDirty = false
	return m.UI.SidebarView
}

// renderContent renders the main content area
func (lm *LayoutManager) renderContent(m *Model) string {
	if !m.UI.ContentDirty && m.UI.ContentView != "" {
		return m.UI.ContentView
	}
	
	contentStyle := lm.styles.Content.Copy().
		Width(lm.contentWidth).
		Height(lm.contentHeight)
	
	var content string
	
	// Show loading state if content is loading
	if m.ContentLoader.IsLoading {
		content = lm.renderLoadingContent(m)
	} else if m.ContentLoader.Error != nil {
		content = lm.renderErrorContent(m)
	} else {
		// Get content based on current page and sidebar selection
		content = lm.getContentForCurrentSelection(m)
		
		// Apply page transition effects
		if m.PageTransition.Active {
			content = lm.applyTransitionEffect(content, m)
		}
		
		// Apply typewriter effect if active
		if m.TypewriterEffect.Active && m.TypewriterEffect.CurrentIndex > 0 && m.TypewriterEffect.CurrentIndex < len(content) {
			content = content[:m.TypewriterEffect.CurrentIndex]
		}
		
		// Legacy typewriter support (keeping for compatibility)
		if m.UI.TypewriterIndex > 0 && m.UI.TypewriterIndex < len(content) {
			content = content[:m.UI.TypewriterIndex]
			if m.UI.ShowCursor {
				content += lm.styles.TypewriterCursor.Render(" ")
			}
		}
	}
	
	// Cache the rendered content
	m.UI.ContentView = contentStyle.Render(content)
	m.UI.ContentDirty = false
	
	return m.UI.ContentView
}

// getContentForCurrentSelection returns content based on current page and sidebar selection
func (lm *LayoutManager) getContentForCurrentSelection(m *Model) string {
	if m.Data.Portfolio == nil {
		return lm.styles.Muted.Render("No portfolio data available")
	}
	
	selectedItem := ""
	if len(m.Navigation.SidebarItems) > m.Navigation.SelectedSidebarIndex {
		selectedItem = m.Navigation.SidebarItems[m.Navigation.SelectedSidebarIndex].ID
	}
	
	switch m.Navigation.CurrentPage {
	case domain.PageAbout:
		return lm.renderAboutContent(m.Data.Portfolio, selectedItem)
	case domain.PageExperience:
		return lm.renderExperienceContent(m.Data.Portfolio, selectedItem)
	case domain.PageProjects:
		return lm.renderProjectsContent(m.Data.Portfolio, selectedItem)
	case domain.PageContact:
		return lm.renderContactContent(m.Data.Portfolio, selectedItem)
	default:
		return lm.styles.Muted.Render("Unknown page")
	}
}

// Content renderers for different pages

func (lm *LayoutManager) renderAboutContent(portfolio *domain.PortfolioData, section string) string {
	var content strings.Builder
	
	switch section {
	case "overview":
		content.WriteString(lm.renderTypewriterTitle("About Me") + "\n\n")
		content.WriteString(lm.styles.ContentBody.Render(portfolio.Profile.Bio) + "\n\n")
		content.WriteString(lm.styles.ContentSubtitle.Render("Title: ") + portfolio.Profile.Title + "\n")
		content.WriteString(lm.styles.ContentSubtitle.Render("Location: ") + portfolio.Profile.Location + "\n")
	case "skills":
		content.WriteString(lm.renderTypewriterTitle("Technical Skills") + "\n\n")
		skillsDisplay := lm.createSkillsDisplay(portfolio.Profile.Skills)
		for _, skill := range skillsDisplay {
			if skill.ShowBar {
				content.WriteString(lm.renderSkillWithProgress(skill) + "\n")
			} else {
				content.WriteString("• " + skill.Name + "\n")
			}
		}
	case "interests":
		content.WriteString(lm.renderTypewriterTitle("Interests") + "\n\n")
		for _, interest := range portfolio.Profile.Interests {
			content.WriteString("• " + interest + "\n")
		}
	case "languages":
		content.WriteString(lm.renderTypewriterTitle("Languages") + "\n\n")
		for _, lang := range portfolio.Profile.Languages {
			content.WriteString("• " + lang + "\n")
		}
	default:
		return lm.renderAboutContent(portfolio, "overview")
	}
	
	return content.String()
}

func (lm *LayoutManager) renderExperienceContent(portfolio *domain.PortfolioData, section string) string {
	var content strings.Builder
	
	if section == "timeline" {
		content.WriteString(lm.renderTypewriterTitle("Work Experience") + "\n\n")
		for _, exp := range portfolio.Experience {
			content.WriteString(lm.styles.ContentSubtitle.Render(exp.Position) + "\n")
			content.WriteString(lm.styles.ContentHighlight.Render(exp.Company) + " • " + exp.Location + "\n")
			content.WriteString(lm.styles.Muted.Render(exp.StartDate.Format("Jan 2006") + " - Present") + "\n\n")
			content.WriteString(exp.Description + "\n\n")
		}
	} else {
		// Show specific experience details
		for _, exp := range portfolio.Experience {
			if exp.ID == section {
				content.WriteString(lm.renderTypewriterTitle(exp.Position) + "\n")
				content.WriteString(lm.styles.ContentSubtitle.Render(exp.Company) + "\n\n")
				content.WriteString(exp.Description + "\n\n")
				
				if len(exp.Achievements) > 0 {
					content.WriteString(lm.styles.ContentSubtitle.Render("Key Achievements:") + "\n")
					for _, achievement := range exp.Achievements {
						content.WriteString("• " + achievement + "\n")
					}
					content.WriteString("\n")
				}
				
				if len(exp.Technologies) > 0 {
					content.WriteString(lm.styles.ContentSubtitle.Render("Technologies:") + "\n")
					for _, tech := range exp.Technologies {
						content.WriteString(lm.styles.Badge.Render(tech) + " ")
					}
					content.WriteString("\n")
				}
				break
			}
		}
	}
	
	return content.String()
}

func (lm *LayoutManager) renderProjectsContent(portfolio *domain.PortfolioData, section string) string {
	var content strings.Builder
	
	content.WriteString(lm.renderTypewriterTitle("Projects") + "\n\n")
	
	for _, project := range portfolio.Projects {
		content.WriteString(lm.styles.ContentSubtitle.Render(project.Name) + "\n")
		content.WriteString(project.Description + "\n")
		
		if len(project.Technologies) > 0 {
			content.WriteString("\nTech: ")
			for _, tech := range project.Technologies {
				content.WriteString(lm.styles.Badge.Render(tech) + " ")
			}
		}
		content.WriteString("\n\n")
	}
	
	return content.String()
}

func (lm *LayoutManager) renderContactContent(portfolio *domain.PortfolioData, section string) string {
	var content strings.Builder
	
	switch section {
	case "info":
		content.WriteString(lm.renderTypewriterTitle("Contact Information") + "\n\n")
		content.WriteString(lm.styles.ContentSubtitle.Render("Email: ") + portfolio.Contact.Email + "\n")
		content.WriteString(lm.styles.ContentSubtitle.Render("Location: ") + portfolio.Contact.Location + "\n")
		if portfolio.Contact.Website != "" {
			content.WriteString(lm.styles.ContentSubtitle.Render("Website: ") + portfolio.Contact.Website + "\n")
		}
	case "social":
		content.WriteString(lm.renderTypewriterTitle("Social Links") + "\n\n")
		for platform, url := range portfolio.Contact.SocialLinks {
			content.WriteString(lm.styles.ContentHighlight.Render(platform) + ": " + url + "\n")
		}
	case "availability":
		content.WriteString(lm.renderTypewriterTitle("Availability") + "\n\n")
		content.WriteString(portfolio.Contact.Availability + "\n")
	default:
		return lm.renderContactContent(portfolio, "info")
	}
	
	return content.String()
}

// updateCachedViews updates any cached views that need refreshing
func (lm *LayoutManager) updateCachedViews(m *Model) {
	// Check if layout dimensions changed
	if m.UI.ViewportWidth != lm.width || m.UI.ViewportHeight != lm.height {
		lm.SetDimensions(m.Width, m.Height)
		m.UI.ViewportWidth = lm.width
		m.UI.ViewportHeight = lm.height
		m.invalidateViews()
	}
}

// renderLoadingContent renders content loading state
func (lm *LayoutManager) renderLoadingContent(m *Model) string {
	var content strings.Builder
	
	// Animated loading spinner
	spinners := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	spinnerIndex := int(time.Now().UnixMilli()/100) % len(spinners)
	spinner := spinners[spinnerIndex]
	
	loadingText := lm.styles.LoadingSpinner.Render(spinner) + " Loading content..."
	content.WriteString(loadingText + "\n\n")
	
	// Progress bar if available
	if m.ContentLoader.Progress > 0 {
		barWidth := 30
		filled := int(m.ContentLoader.Progress * float64(barWidth))
		bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
		progressText := fmt.Sprintf("[%s] %.0f%%", bar, m.ContentLoader.Progress*100)
		content.WriteString(lm.styles.ProgressBar.Render(progressText) + "\n")
	}
	
	return content.String()
}

// renderErrorContent renders content error state
func (lm *LayoutManager) renderErrorContent(m *Model) string {
	var content strings.Builder
	
	content.WriteString(lm.styles.Error.Render("⚠ Error Loading Content") + "\n\n")
	content.WriteString(lm.styles.Muted.Render(m.ContentLoader.Error.Error()) + "\n\n")
	content.WriteString(lm.styles.Body.Render("Please try navigating to a different section or refresh the page.") + "\n")
	
	return content.String()
}

// applyTransitionEffect applies fade transition effects to content
func (lm *LayoutManager) applyTransitionEffect(content string, m *Model) string {
	if !m.PageTransition.Active {
		return content
	}
	
	progress := m.PageTransition.Progress
	
	switch m.PageTransition.Stage {
	case 1: // fade_out
		// Reduce opacity by reducing character visibility
		opacity := 1.0 - (progress * 2.0) // Fade out in first half
		if opacity < 0 {
			opacity = 0
		}
		return lm.applyOpacity(content, opacity)
		
	case 2: // fade_in
		// Increase opacity
		opacity := (progress - 0.5) * 2.0 // Fade in in second half
		if opacity < 0 {
			opacity = 0
		}
		if opacity > 1.0 {
			opacity = 1.0
		}
		return lm.applyOpacity(content, opacity)
		
	default:
		return content
	}
}

// applyOpacity simulates opacity by color manipulation
func (lm *LayoutManager) applyOpacity(content string, opacity float64) string {
	if opacity >= 1.0 {
		return content
	}
	
	if opacity <= 0.0 {
		// Return empty space to maintain layout
		lines := strings.Split(content, "\n")
		emptyLines := make([]string, len(lines))
		for i := range emptyLines {
			emptyLines[i] = ""
		}
		return strings.Join(emptyLines, "\n")
	}
	
	// Simple opacity simulation by making text dimmer
	if opacity < 0.5 {
		return lm.styles.Dim.Render(content)
	} else {
		return lm.styles.Muted.Render(content)
	}
}

// renderTypewriterTitle renders a title with optional typewriter effect
func (lm *LayoutManager) renderTypewriterTitle(title string) string {
	// For now, just render the styled title
	// The typewriter effect will be applied later in the content rendering pipeline
	return lm.styles.ContentTitle.Render(title)
}

// startTypewriterEffect initiates a typewriter effect for the given text
func (lm *LayoutManager) startTypewriterEffect(m *Model, text string, target string) tea.Cmd {
	// Skip if reduced motion is enabled or performance is poor
	if m.MotionPreferences.ShouldSkipAnimation() || m.PerformanceMetrics.ShouldReduceAnimations() {
		return nil
	}
	
	m.TypewriterEffect.Text = text
	m.TypewriterEffect.CurrentIndex = 0
	m.TypewriterEffect.Active = true
	m.TypewriterEffect.Target = target
	
	return tea.Tick(m.TypewriterEffect.Speed, func(t time.Time) tea.Msg {
		return TypewriterMsg{
			Text:     text,
			Index:    1,
			Target:   target,
			Complete: false,
		}
	})
}

// createSkillsDisplay converts skill strings to SkillDisplay objects with progress levels
func (lm *LayoutManager) createSkillsDisplay(skills []string) []domain.SkillDisplay {
	// Map skills to proficiency levels
	skillLevels := map[string]float64{
		// Primary skills (Expert)
		"TypeScript": 0.95,
		"React":      0.95,
		"Node.js":    0.90,
		"JavaScript": 0.95,
		"HTML":       0.95,
		"CSS":        0.90,
		
		// Backend skills (Advanced)
		".NET":       0.85,
		"SQL":        0.85,
		"REST Api's": 0.90,
		"REST APIs":  0.90,
		
		// Infrastructure (Advanced/Intermediate)
		"AWS":        0.85,
		"Docker":     0.80,
		"Redis":      0.75,
		
		// Development tools (Advanced)
		"Git":          0.90,
		"System Design": 0.80,
		"DevOps":       0.75,
		"Next.js":      0.85,
		
		// Default level for unlisted skills
	}
	
	var skillsDisplay []domain.SkillDisplay
	for _, skill := range skills {
		level, exists := skillLevels[skill]
		if !exists {
			level = 0.70 // Default intermediate level
		}
		
		skillsDisplay = append(skillsDisplay, domain.SkillDisplay{
			Name:    skill,
			Level:   level,
			ShowBar: true, // Show progress bars for all skills
		})
	}
	
	return skillsDisplay
}

// renderSkillWithProgress renders a skill with a progress bar
func (lm *LayoutManager) renderSkillWithProgress(skill domain.SkillDisplay) string {
	// Create progress bar
	barWidth := 16
	filled := int(skill.Level * float64(barWidth))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	
	// Determine skill level text
	var levelText string
	switch {
	case skill.Level >= 0.90:
		levelText = "Expert"
	case skill.Level >= 0.80:
		levelText = "Advanced"
	case skill.Level >= 0.70:
		levelText = "Intermediate"
	default:
		levelText = "Beginner"
	}
	
	// Format: "Go Programming     [████████████░░░░] Expert"
	skillName := skill.Name
	if len(skillName) < 18 {
		skillName = skillName + strings.Repeat(" ", 18-len(skillName))
	} else if len(skillName) > 18 {
		skillName = skillName[:18]
	}
	
	return fmt.Sprintf("%s [%s] %s", 
		skillName,
		lm.styles.ProgressFilled.Render(bar),
		lm.styles.Muted.Render(levelText))
}