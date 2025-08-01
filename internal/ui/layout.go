package ui

import (
	"ssh-portfolio/internal/domain"
	"github.com/charmbracelet/lipgloss"
	"strings"
)

// LayoutManager handles the 3-panel layout rendering and focus management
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
	
	// Apply focus styling
	if m.Navigation.FocusArea == domain.FocusHeader {
		headerStyle = headerStyle.BorderForeground(lm.styles.Theme.Focus)
	}
	
	// Render navigation items
	var navItems []string
	for i, item := range m.Navigation.NavItems {
		var style lipgloss.Style
		
		// Determine style based on selection and focus
		if item.Selected && m.Navigation.FocusArea == domain.FocusHeader {
			style = lm.styles.NavItemFocused
		} else if item.Selected {
			style = lm.styles.NavItemSelected
		} else {
			style = lm.styles.NavItem
		}
		
		// Add focus indicator for currently focused nav item
		prefix := ""
		if m.Navigation.FocusArea == domain.FocusHeader && i == m.Navigation.SelectedNavIndex {
			prefix = "▶ "
		}
		
		itemText := prefix + item.Hotkey + ". " + item.Label
		navItems = append(navItems, style.Render(itemText))
	}
	
	// Join navigation items
	navContent := lipgloss.JoinHorizontal(lipgloss.Left, navItems...)
	
	// Add help text on the right
	helpText := lm.styles.Muted.Render("Tab: Navigate • hjkl/arrows: Move • 1-4: Pages • q: Quit")
	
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
	
	// Apply focus styling
	if m.Navigation.FocusArea == domain.FocusSidebar {
		sidebarStyle = sidebarStyle.BorderForeground(lm.styles.Theme.Focus)
	}
	
	// Render sidebar items
	var items []string
	for i, item := range m.Navigation.SidebarItems {
		var style lipgloss.Style
		
		// Determine style based on selection and focus
		if item.Selected && m.Navigation.FocusArea == domain.FocusSidebar {
			style = lm.styles.SidebarItemFocused
		} else if item.Selected {
			style = lm.styles.SidebarItemSelected
		} else {
			style = lm.styles.SidebarItem
		}
		
		// Add selection indicator
		prefix := "  "
		if m.Navigation.FocusArea == domain.FocusSidebar && i == m.Navigation.SelectedSidebarIndex {
			prefix = "▶ "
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
	
	// Apply focus styling
	if m.Navigation.FocusArea == domain.FocusContent {
		contentStyle = contentStyle.
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lm.styles.Theme.Focus).
			BorderLeft(true)
	}
	
	// Get content based on current page and sidebar selection
	content := lm.getContentForCurrentSelection(m)
	
	// Apply typewriter effect if active
	if m.UI.TypewriterIndex > 0 && m.UI.TypewriterIndex < len(content) {
		content = content[:m.UI.TypewriterIndex]
		if m.UI.ShowCursor {
			content += lm.styles.TypewriterCursor.Render(" ")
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
		content.WriteString(lm.styles.ContentTitle.Render("About Me") + "\n\n")
		content.WriteString(lm.styles.ContentBody.Render(portfolio.Profile.Bio) + "\n\n")
		content.WriteString(lm.styles.ContentSubtitle.Render("Title: ") + portfolio.Profile.Title + "\n")
		content.WriteString(lm.styles.ContentSubtitle.Render("Location: ") + portfolio.Profile.Location + "\n")
	case "skills":
		content.WriteString(lm.styles.ContentTitle.Render("Technical Skills") + "\n\n")
		for _, skill := range portfolio.Profile.Skills {
			content.WriteString("• " + skill + "\n")
		}
	case "interests":
		content.WriteString(lm.styles.ContentTitle.Render("Interests") + "\n\n")
		for _, interest := range portfolio.Profile.Interests {
			content.WriteString("• " + interest + "\n")
		}
	case "languages":
		content.WriteString(lm.styles.ContentTitle.Render("Languages") + "\n\n")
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
		content.WriteString(lm.styles.ContentTitle.Render("Work Experience") + "\n\n")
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
				content.WriteString(lm.styles.ContentTitle.Render(exp.Position) + "\n")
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
	
	content.WriteString(lm.styles.ContentTitle.Render("Projects") + "\n\n")
	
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
		content.WriteString(lm.styles.ContentTitle.Render("Contact Information") + "\n\n")
		content.WriteString(lm.styles.ContentSubtitle.Render("Email: ") + portfolio.Contact.Email + "\n")
		content.WriteString(lm.styles.ContentSubtitle.Render("Location: ") + portfolio.Contact.Location + "\n")
		if portfolio.Contact.Website != "" {
			content.WriteString(lm.styles.ContentSubtitle.Render("Website: ") + portfolio.Contact.Website + "\n")
		}
	case "social":
		content.WriteString(lm.styles.ContentTitle.Render("Social Links") + "\n\n")
		for platform, url := range portfolio.Contact.SocialLinks {
			content.WriteString(lm.styles.ContentHighlight.Render(platform) + ": " + url + "\n")
		}
	case "availability":
		content.WriteString(lm.styles.ContentTitle.Render("Availability") + "\n\n")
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