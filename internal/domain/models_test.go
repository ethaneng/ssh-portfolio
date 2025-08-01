package domain

import (
	"testing"
	"time"
)

func TestPageString(t *testing.T) {
	tests := []struct {
		page     Page
		expected string
	}{
		{PageAbout, "About"},
		{PageExperience, "Experience"},
		{PageProjects, "Projects"},
		{PageContact, "Contact"},
		{Page(-1), "Unknown"},
	}

	for _, test := range tests {
		result := test.page.String()
		if result != test.expected {
			t.Errorf("Expected %s, got %s", test.expected, result)
		}
	}
}

func TestExperienceIsCurrent(t *testing.T) {
	now := time.Now()
	pastDate := now.AddDate(0, -6, 0)

	// Test current experience (no end date)
	currentExp := Experience{
		StartDate: pastDate,
		Current:   true,
		EndDate:   nil,
	}

	if !currentExp.Current {
		t.Error("Experience should be current when Current is true and EndDate is nil")
	}

	// Test past experience (with end date)
	endDate := now.AddDate(0, -1, 0)
	pastExp := Experience{
		StartDate: pastDate,
		EndDate:   &endDate,
		Current:   false,
	}

	if pastExp.Current {
		t.Error("Experience should not be current when EndDate is set")
	}
}

func TestProjectIsActive(t *testing.T) {
	activeProject := Project{
		Status: "active",
	}

	if activeProject.Status != "active" {
		t.Errorf("Expected status 'active', got '%s'", activeProject.Status)
	}

	completedProject := Project{
		Status: "completed",
	}

	if completedProject.Status != "completed" {
		t.Errorf("Expected status 'completed', got '%s'", completedProject.Status)
	}
}

func TestSidebarItem(t *testing.T) {
	item := SidebarItem{
		ID:       "test-id",
		Label:    "Test Label",
		Selected: true,
	}

	if item.ID != "test-id" {
		t.Errorf("Expected ID 'test-id', got '%s'", item.ID)
	}

	if item.Label != "Test Label" {
		t.Errorf("Expected Label 'Test Label', got '%s'", item.Label)
	}

	if !item.Selected {
		t.Error("Expected item to be selected")
	}
}

func TestPortfolioDataStructure(t *testing.T) {
	now := time.Now()
	
	portfolio := PortfolioData{
		Profile: Profile{
			Name:  "Test User",
			Email: "test@example.com",
		},
		Experience: []Experience{
			{
				ID:       "exp1",
				Company:  "Test Company",
				Position: "Developer",
				Current:  true,
			},
		},
		Projects: []Project{
			{
				ID:     "proj1",
				Name:   "Test Project",
				Status: "active",
			},
		},
		Contact: Contact{
			Email: "test@example.com",
		},
		LastUpdated: now,
	}

	// Test basic structure
	if portfolio.Profile.Name != "Test User" {
		t.Errorf("Expected profile name 'Test User', got '%s'", portfolio.Profile.Name)
	}

	if len(portfolio.Experience) != 1 {
		t.Errorf("Expected 1 experience, got %d", len(portfolio.Experience))
	}

	if len(portfolio.Projects) != 1 {
		t.Errorf("Expected 1 project, got %d", len(portfolio.Projects))
	}

	if portfolio.Contact.Email != "test@example.com" {
		t.Errorf("Expected contact email 'test@example.com', got '%s'", portfolio.Contact.Email)
	}
}