package ui

import (
	"ssh-portfolio/internal/domain"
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
	Ready    bool
	Width    int
	Height   int
	Quitting bool
	
	// UI components
	layoutManager *LayoutManager
	styles        *Styles
}

// NavigationModel handles navigation state and logic
type NavigationModel struct {
	CurrentPage    domain.Page
	FocusArea      domain.FocusArea  
	SidebarItems   []domain.SidebarItem
	SelectedSidebarIndex int
	NavItems       []NavItem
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
			FocusArea:           domain.FocusHeader,
			SidebarItems:        generateSidebarItems(domain.PageAbout, portfolio),
			SelectedSidebarIndex: 0,
			NavItems:            navItems,
			SelectedNavIndex:    0,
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
		Ready:         false,
		Quitting:      false,
		layoutManager: layoutManager,
		styles:        styles,
	}
	
	// Initialize sidebar selection
	model.updateSidebarSelection()
	
	return model
}

// Init implements the Bubbletea init interface
func (m *Model) Init() tea.Cmd {
	// Initialize the model - could return initial commands here
	return nil
}

// Update implements the Bubbletea update interface
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	// Handle global messages first
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.handleWindowResize(msg)
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			m.Quitting = true
			return m, tea.Quit
		}
		// Continue processing the key message for focus-specific handling
	}

	// Route message to appropriate handler based on focus
	switch m.Navigation.FocusArea {
	case domain.FocusHeader:
		cmd = m.handleHeaderInput(msg)
	case domain.FocusSidebar:
		cmd = m.handleSidebarInput(msg)
	case domain.FocusContent:
		cmd = m.handleContentInput(msg)
	}

	if cmd != nil {
		cmds = append(cmds, cmd)
	}

	// Handle navigation changes
	if m.navigationChanged() {
		m.updateSidebarItems()
		m.invalidateViews()
	}

	return m, tea.Batch(cmds...)
}

// View implements the Bubbletea view interface  
func (m *Model) View() string {
	if m.Quitting {
		return "\n  👋 Thanks for visiting my portfolio!\n\n"
	}

	// Use the layout manager to render the view
	return m.layoutManager.RenderLayout(m)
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

func (m *Model) handleHeaderInput(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			m.Navigation.FocusArea = domain.FocusSidebar
			m.UI.HeaderDirty = true
			m.UI.SidebarDirty = true
		case "1", "2", "3", "4":
			return m.handlePageHotkey(msg.String())
		case "left", "h":
			m.navigatePrevPage()
		case "right", "l":
			m.navigateNextPage()
		}
	}
	return nil
}

func (m *Model) handleSidebarInput(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			m.Navigation.FocusArea = domain.FocusContent
			m.UI.SidebarDirty = true
			m.UI.ContentDirty = true
		case "up", "k":
			m.navigatePrevSidebarItem()
			return nil
		case "down", "j":
			m.navigateNextSidebarItem()
			return nil
		case "enter":
			m.selectSidebarItem()
			return nil
		}
	}
	return nil
}

func (m *Model) handleContentInput(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			m.Navigation.FocusArea = domain.FocusHeader
			m.UI.ContentDirty = true
			m.UI.HeaderDirty = true
		case "up", "k":
			// Handle content scrolling
		case "down", "j":
			// Handle content scrolling
		}
	}
	return nil
}

func (m *Model) handlePageHotkey(key string) tea.Cmd {
	var page domain.Page
	switch key {
	case "1":
		page = domain.PageAbout
	case "2":
		page = domain.PageExperience
	case "3":
		page = domain.PageProjects
	case "4":
		page = domain.PageContact
	default:
		return nil
	}
	
	if page != m.Navigation.CurrentPage {
		m.Navigation.CurrentPage = page
		m.updateNavSelection()
		return nil
	}
	return nil
}

func (m *Model) navigatePrevPage() {
	if m.Navigation.SelectedNavIndex > 0 {
		m.Navigation.SelectedNavIndex--
		m.Navigation.CurrentPage = m.Navigation.NavItems[m.Navigation.SelectedNavIndex].Page
		m.updateNavSelection()
	}
}

func (m *Model) navigateNextPage() {
	if m.Navigation.SelectedNavIndex < len(m.Navigation.NavItems)-1 {
		m.Navigation.SelectedNavIndex++
		m.Navigation.CurrentPage = m.Navigation.NavItems[m.Navigation.SelectedNavIndex].Page
		m.updateNavSelection()
	}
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

func (m *Model) navigationChanged() bool {
	// Simple change detection - in a real implementation, you'd compare states
	return m.UI.HeaderDirty || m.UI.SidebarDirty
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