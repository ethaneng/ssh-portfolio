package ui

import (
	"ssh-portfolio/internal/data"
	"ssh-portfolio/internal/domain"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNewModel(t *testing.T) {
	portfolio := data.LoadSamplePortfolio()
	model := NewModel(portfolio)

	// Test initial state
	if model.Ready {
		t.Error("Expected model to not be ready initially")
	}

	if model.Quitting {
		t.Error("Expected model to not be quitting initially")
	}

	// Test navigation state
	if model.Navigation.CurrentPage != domain.PageAbout {
		t.Errorf("Expected current page to be About, got %v", model.Navigation.CurrentPage)
	}

	if model.Navigation.FocusArea != domain.FocusHeader {
		t.Errorf("Expected focus area to be Header, got %v", model.Navigation.FocusArea)
	}

	// Test nav items
	if len(model.Navigation.NavItems) != 4 {
		t.Errorf("Expected 4 nav items, got %d", len(model.Navigation.NavItems))
	}

	// Test data
	if model.Data.Portfolio == nil {
		t.Error("Expected portfolio data to be set")
	}

	// Test UI components
	if model.layoutManager == nil {
		t.Error("Expected layout manager to be initialized")
	}

	if model.styles == nil {
		t.Error("Expected styles to be initialized")
	}
}

func TestModelImplementsTeaModel(t *testing.T) {
	portfolio := data.LoadSamplePortfolio()
	model := NewModel(portfolio)

	// Test that model implements tea.Model interface
	var _ tea.Model = model

	// Test Init method
	cmd := model.Init()
	if cmd != nil {
		t.Error("Expected Init to return nil command")
	}
}

func TestModelUpdate(t *testing.T) {
	portfolio := data.LoadSamplePortfolio()
	model := NewModel(portfolio)

	// Test window resize
	resizeMsg := tea.WindowSizeMsg{Width: 80, Height: 24}
	updatedModel, cmd := model.Update(resizeMsg)

	if cmd != nil {
		t.Error("Expected no command from window resize")
	}

	if updatedModel.(*Model).Width != 80 {
		t.Errorf("Expected width 80, got %d", updatedModel.(*Model).Width)
	}

	if updatedModel.(*Model).Height != 24 {
		t.Errorf("Expected height 24, got %d", updatedModel.(*Model).Height)
	}

	// Test quit key
	quitMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	updatedModel, cmd = model.Update(quitMsg)

	if !updatedModel.(*Model).Quitting {
		t.Error("Expected model to be quitting after 'q' key")
	}

	if cmd == nil {
		t.Error("Expected quit command to be returned")
	}
}

func TestModelView(t *testing.T) {
	portfolio := data.LoadSamplePortfolio()
	model := NewModel(portfolio)

	// Test loading view
	view := model.View()
	if view == "" {
		t.Error("Expected non-empty view")
	}

	// Test ready view
	model.Ready = true
	view = model.View()
	if view == "" {
		t.Error("Expected non-empty ready view")
	}

	// Test quitting view
	model.Quitting = true
	view = model.View()
	if view == "" {
		t.Error("Expected non-empty quitting view")
	}
}

func TestNavigationChanges(t *testing.T) {
	portfolio := data.LoadSamplePortfolio()
	model := NewModel(portfolio)

	// Test page navigation
	originalPage := model.Navigation.CurrentPage
	model.Navigation.CurrentPage = domain.PageExperience
	model.updateNavSelection()

	if model.Navigation.CurrentPage == originalPage {
		t.Error("Expected page to change")
	}

	// Check that nav items are updated
	selectedCount := 0
	for _, item := range model.Navigation.NavItems {
		if item.Selected {
			selectedCount++
		}
	}

	if selectedCount != 1 {
		t.Errorf("Expected exactly 1 selected nav item, got %d", selectedCount)
	}
}

func TestSidebarGeneration(t *testing.T) {
	portfolio := data.LoadSamplePortfolio()

	// Test About page sidebar
	aboutItems := generateSidebarItems(domain.PageAbout, portfolio)
	if len(aboutItems) == 0 {
		t.Error("Expected sidebar items for About page")
	}

	// Test Experience page sidebar
	expItems := generateSidebarItems(domain.PageExperience, portfolio)
	if len(expItems) == 0 {
		t.Error("Expected sidebar items for Experience page")
	}

	// Should have timeline plus experience entries
	expectedMinItems := 1 + len(portfolio.Experience)
	if len(expItems) < expectedMinItems {
		t.Errorf("Expected at least %d items for Experience page, got %d", expectedMinItems, len(expItems))
	}

	// Test Projects page sidebar
	projItems := generateSidebarItems(domain.PageProjects, portfolio)
	if len(projItems) == 0 {
		t.Error("Expected sidebar items for Projects page")
	}

	// Test Contact page sidebar
	contactItems := generateSidebarItems(domain.PageContact, portfolio)
	if len(contactItems) == 0 {
		t.Error("Expected sidebar items for Contact page")
	}
}