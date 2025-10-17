package ui

import (
	"ssh-portfolio/internal/domain"
	tea "github.com/charmbracelet/bubbletea"
	"time"
)

// Message types for the application

// NavigationMsg represents navigation-related messages
type NavigationMsg struct {
	Type NavigationMsgType
	Data interface{}
}

type NavigationMsgType int

const (
	NavPageChange NavigationMsgType = iota
	NavFocusChange  
	NavSidebarSelect
	NavContentScroll
)

// PageChangeMsg specifically for page changes
type PageChangeMsg struct {
	FromPage domain.Page
	ToPage   domain.Page
}

// FocusChangeMsg removed - no longer using focus areas

// SidebarSelectMsg for sidebar item selection
type SidebarSelectMsg struct {
	ItemID    string
	ItemIndex int
}

// ContentScrollMsg for content scrolling
type ContentScrollMsg struct {
	Direction ScrollDirection
	Amount    int
}

type ScrollDirection int

const (
	ScrollUp ScrollDirection = iota
	ScrollDown
	ScrollPageUp
	ScrollPageDown
)

// DataMsg represents data-related messages
type DataMsg struct {
	Type DataMsgType
	Data interface{}
}

type DataMsgType int

const (
	DataLoad DataMsgType = iota
	DataUpdate
	DataCache
	DataError
)

// DataLoadMsg for loading portfolio data
type DataLoadMsg struct {
	Portfolio *domain.PortfolioData
	Source    string
}

// DataUpdateMsg for updating specific data
type DataUpdateMsg struct {
	Section string
	Data    interface{}
}

// DataCacheMsg for cache operations
type DataCacheMsg struct {
	Key     string
	Content *domain.ContentSection
	TTL     time.Duration
}

// DataErrorMsg for data-related errors
type DataErrorMsg struct {
	Error   error
	Context string
}

// UIMsg represents UI-related messages
type UIMsg struct {
	Type UIMsgType 
	Data interface{}
}

type UIMsgType int

const (
	UIResize UIMsgType = iota
	UIInvalidate
	UIAnimate
	UIThemeChange
)

// UIResizeMsg for window/terminal resize
type UIResizeMsg struct {
	Width  int
	Height int
}

// UIInvalidateMsg for cache invalidation
type UIInvalidateMsg struct {
	Areas []string // "header", "sidebar", "content", "all"
}

// UIAnimateMsg for animations
type UIAnimateMsg struct {
	Type     AnimationType
	Target   string
	Duration time.Duration  
}

type AnimationType int

const (
	AnimTypewriter AnimationType = iota
	AnimFadeIn
	AnimSlideIn
	AnimHighlight
)

// SessionMsg represents session-related messages  
type SessionMsg struct {
	Type SessionMsgType
	Data interface{}
}

type SessionMsgType int

const (
	SessionStart SessionMsgType = iota
	SessionEnd
	SessionActivity
	SessionTimeout
)

// SessionStartMsg for new sessions
type SessionStartMsg struct {
	SessionID string
	UserIP    string
	StartTime time.Time
}

// SessionEndMsg for session termination
type SessionEndMsg struct {
	SessionID string
	Reason    string
}

// SessionActivityMsg for session activity tracking
type SessionActivityMsg struct {
	SessionID string
	Activity  string
	Timestamp time.Time
}

// Command generators for common operations

// NavigateToPage creates a command to navigate to a specific page
func NavigateToPage(page domain.Page) tea.Cmd {
	return func() tea.Msg {
		return NavigationMsg{
			Type: NavPageChange,
			Data: PageChangeMsg{ToPage: page},
		}
	}
}

// ChangeFocus removed - no longer using focus areas

// SelectSidebarItem creates a command to select a sidebar item
func SelectSidebarItem(itemID string, index int) tea.Cmd {
	return func() tea.Msg {
		return NavigationMsg{
			Type: NavSidebarSelect,
			Data: SidebarSelectMsg{
				ItemID:    itemID,
				ItemIndex: index,
			},
		}
	}
}

// ScrollContent creates a command to scroll content
func ScrollContent(direction ScrollDirection, amount int) tea.Cmd {
	return func() tea.Msg {
		return NavigationMsg{
			Type: NavContentScroll,
			Data: ContentScrollMsg{
				Direction: direction,
				Amount:    amount,
			},
		}
	}
}

// LoadPortfolioData creates a command to load portfolio data
func LoadPortfolioData(portfolio *domain.PortfolioData) tea.Cmd {
	return func() tea.Msg {
		return DataMsg{
			Type: DataLoad,
			Data: DataLoadMsg{
				Portfolio: portfolio,
				Source:    "file",
			},
		}
	}
}

// InvalidateUI creates a command to invalidate UI cache
func InvalidateUI(areas ...string) tea.Cmd {
	return func() tea.Msg {
		return UIMsg{
			Type: UIInvalidate,
			Data: UIInvalidateMsg{Areas: areas},
		}
	}
}

// StartTypewriter creates a command to start typewriter animation
func StartTypewriter(target string, duration time.Duration) tea.Cmd {
	return func() tea.Msg {
		return UIMsg{
			Type: UIAnimate,
			Data: UIAnimateMsg{
				Type:     AnimTypewriter,
				Target:   target,
				Duration: duration,
			},
		}
	}
}

// Tick creates a periodic tick command for animations
func Tick(duration time.Duration) tea.Cmd {
	return tea.Tick(duration, func(time.Time) tea.Msg {
		return TickMsg{}
	})
}

// TickMsg represents a periodic tick for animations
type TickMsg struct{}

// ConnectionMsg represents connection state changes
type ConnectionMsg struct {
	Stage   int
	Message string
	Progress float64
}

// NavigationFeedbackMsg represents navigation feedback events
type NavigationFeedbackMsg struct {
	Action        string
	TransitionDir int
	Timestamp     time.Time
}

// LoadingMsg represents loading state changes
type LoadingMsg struct {
	IsLoading bool
	Message   string
	Progress  float64
	Error     error
}

// PageTransitionMsg represents page transition events
type PageTransitionMsg struct {
	Stage    int // 0=start, 1=fade_out, 2=fade_in, 3=complete
	FromPage domain.Page
	ToPage   domain.Page
	Progress float64
}

// TypewriterMsg represents typewriter animation events
type TypewriterMsg struct {
	Text   string
	Index  int
	Target string
	Complete bool
}

// Message handlers

// HandleNavigationMsg processes navigation messages
func (m *Model) HandleNavigationMsg(msg NavigationMsg) tea.Cmd {
	switch msg.Type {
	case NavPageChange:
		if data, ok := msg.Data.(PageChangeMsg); ok {
			return m.handlePageChange(data)
		}
	// NavFocusChange removed - no longer using focus areas
	case NavSidebarSelect:
		if data, ok := msg.Data.(SidebarSelectMsg); ok {
			return m.handleSidebarSelect(data)
		}
	case NavContentScroll:
		if data, ok := msg.Data.(ContentScrollMsg); ok {
			return m.handleContentScroll(data)
		}
	}
	return nil
}

// HandleDataMsg processes data messages
func (m *Model) HandleDataMsg(msg DataMsg) tea.Cmd {
	switch msg.Type {
	case DataLoad:
		if data, ok := msg.Data.(DataLoadMsg); ok {
			return m.handleDataLoad(data)
		}
	case DataUpdate:
		if data, ok := msg.Data.(DataUpdateMsg); ok {
			return m.handleDataUpdate(data)
		}
	case DataCache:
		if data, ok := msg.Data.(DataCacheMsg); ok {
			return m.handleDataCache(data)
		}
	case DataError:
		if data, ok := msg.Data.(DataErrorMsg); ok {
			return m.handleDataError(data)
		}
	}
	return nil
}

// HandleUIMsg processes UI messages
func (m *Model) HandleUIMsg(msg UIMsg) tea.Cmd {
	switch msg.Type {
	case UIResize:
		if data, ok := msg.Data.(UIResizeMsg); ok {
			return m.handleUIResize(data)
		}
	case UIInvalidate:
		if data, ok := msg.Data.(UIInvalidateMsg); ok {
			return m.handleUIInvalidate(data)
		}
	case UIAnimate:
		if data, ok := msg.Data.(UIAnimateMsg); ok {
			return m.handleUIAnimate(data)
		}
	}
	return nil
}

// Individual handler implementations

func (m *Model) handlePageChange(msg PageChangeMsg) tea.Cmd {
	m.Navigation.CurrentPage = msg.ToPage
	m.updateNavSelection()
	m.updateSidebarItems()
	m.invalidateViews()
	return nil
}

// handleFocusChange removed - no longer using focus areas

func (m *Model) handleSidebarSelect(msg SidebarSelectMsg) tea.Cmd {
	m.Navigation.SelectedSidebarIndex = msg.ItemIndex
	m.updateSidebarSelection()
	m.UI.ContentDirty = true
	return nil
}

func (m *Model) handleContentScroll(msg ContentScrollMsg) tea.Cmd {
	// Implement content scrolling logic
	m.UI.ContentDirty = true
	return nil
}

func (m *Model) handleDataLoad(msg DataLoadMsg) tea.Cmd {
	m.Data.Portfolio = msg.Portfolio
	m.Data.LastUpdated = time.Now().Unix()
	m.invalidateViews()
	return nil
}

func (m *Model) handleDataUpdate(msg DataUpdateMsg) tea.Cmd {
	// Update specific data section
	m.Data.LastUpdated = time.Now().Unix()
	m.invalidateViews()
	return nil
}

func (m *Model) handleDataCache(msg DataCacheMsg) tea.Cmd {
	m.Data.ContentCache[msg.Key] = msg.Content
	return nil
}

func (m *Model) handleDataError(msg DataErrorMsg) tea.Cmd {
	// Handle data errors - could show error in UI
	return nil
}

func (m *Model) handleUIResize(msg UIResizeMsg) tea.Cmd {
	m.Width = msg.Width
	m.Height = msg.Height
	m.UI.ViewportWidth = msg.Width
	m.UI.ViewportHeight = msg.Height
	m.UI.ContentWidth = msg.Width - m.UI.SidebarWidth - 4
	m.UI.ContentHeight = msg.Height - m.UI.HeaderHeight - 2
	m.invalidateViews()
	return nil
}

func (m *Model) handleUIInvalidate(msg UIInvalidateMsg) tea.Cmd {
	for _, area := range msg.Areas {
		switch area {
		case "header":
			m.UI.HeaderDirty = true
		case "sidebar":
			m.UI.SidebarDirty = true
		case "content":
			m.UI.ContentDirty = true
		case "all":
			m.invalidateViews()
		}
	}
	return nil
}

func (m *Model) handleUIAnimate(msg UIAnimateMsg) tea.Cmd {
	switch msg.Type {
	case AnimTypewriter:
		m.UI.TypewriterIndex = 0
		return Tick(100 * time.Millisecond)
	default:
		return nil
	}
}