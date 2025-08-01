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

// FocusArea represents which UI area has focus
type FocusArea int

const (
	FocusHeader FocusArea = iota
	FocusSidebar
	FocusContent
)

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