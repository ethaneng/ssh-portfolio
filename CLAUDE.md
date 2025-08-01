# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Essential Commands

### Development Commands
- `make run` - Build and run the SSH server (starts on localhost:2222)
- `make dev` - Run with hot reload using Air (automatically installed via `make install-tools`)
- `make generate-key` - Generate SSH host key for development (required for first run)
- `make deps` - Download and tidy Go dependencies

### Testing & Quality
- `go test ./internal/config -v` - Run tests for a specific package
- `go test ./... -v` - Run all tests
- `make test-coverage` - Generate HTML coverage report
- `make format` - Format all Go code with gofmt
- `make lint` - Run golangci-lint (install via `make install-tools`)

### SSH Access for Testing
```bash
ssh -p 2222 localhost
```

### Configuration
Environment variables are loaded in `internal/config/config.go`. Key variables:
- `SSH_PORT=2222` (default)
- `SSH_HOST_KEY_PATH=./keys/ssh_host_key` (default)
- `DEBUG=true` for debug logging

## Architecture Overview

This is a terminal-based portfolio application that users access via SSH, built with Go and the Charm ecosystem (Bubbletea, Lipgloss, Wish).

### Core Architecture Pattern: Composite Model with Message Passing

The application uses a **composite model pattern** where the main `ui.Model` contains separate models for different concerns:

```go
type Model struct {
    Navigation *NavigationModel  // Page/focus state
    Data       *DataModel       // Portfolio content & caching
    UI         *UIModel         // Rendering state & view cache
    Session    *SessionModel    // SSH session info
    
    layoutManager *LayoutManager // 3-panel layout rendering
    styles        *Styles        // Lipgloss theme system
}
```

### Message-Based State Updates

Instead of direct state mutations, the app uses structured messages (`internal/ui/messages.go`):
- `NavigationMsg` - Page changes, focus changes, sidebar selection
- `DataMsg` - Portfolio data loading/updates
- `UIMsg` - View invalidation, animations, theming
- `SessionMsg` - SSH session lifecycle events

Each message type has dedicated handlers in the model that ensure consistent state updates.

### 3-Panel Layout System

The UI has a persistent layout managed by `LayoutManager` (`internal/ui/layout.go`):
1. **Header**: Navigation tabs with hotkeys (1-4 for pages)
2. **Sidebar**: Context-sensitive items based on current page
3. **Content**: Main content area with scrollable text

Navigation flow: Tab cycles between areas → vim keys/arrows navigate within focused area → Enter selects items.

### SSH Server Architecture

The SSH server (`internal/server/server.go`) uses Wish middleware layers:
1. **RateLimitMiddleware** - Per-IP connection limiting
2. **SessionMiddleware** - Connection tracking and cleanup
3. **SecurityHeadersMiddleware** - Security banners
4. **BubbletteaMiddleware** - Connects SSH sessions to TUI models
5. **LoggingMiddleware** - Connection logging

Each SSH connection gets its own Bubbletea program instance with portfolio data loaded from `internal/data/portfolio.go`.

### Performance: View Caching with Selective Invalidation

The `UIModel` caches rendered views and uses dirty flags:
```go
type UIModel struct {
    HeaderView   string
    SidebarView  string  
    ContentView  string
    
    HeaderDirty  bool
    SidebarDirty bool
    ContentDirty bool
}
```

Only dirty views are re-rendered, with the `LayoutManager` handling the composition.

### Domain-Driven Package Structure

- `internal/domain/` - Core types (`Page`, `FocusArea`, `PortfolioData`)
- `internal/ui/` - All TUI components (models, messages, styles, layout)
- `internal/server/` - SSH server implementation
- `internal/middleware/` - Security, rate limiting, session management
- `internal/config/` - Environment-based configuration
- `internal/data/` - Portfolio content (edit this to customize your portfolio)

### Styling System

The app uses a GitHub-inspired terminal theme defined in `internal/ui/styles.go`. The `Styles` struct contains Lipgloss styles for all UI components, with methods like `GetFocusStyle()` for dynamic styling based on focus state.

### Content Customization

Portfolio data is defined in `internal/data/portfolio.go` as a `PortfolioData` struct. Edit this file to customize:
- Personal info (`Profile`)
- Work experience (`[]Experience`) 
- Projects (`[]Project`)
- Contact info (`Contact`)

The UI automatically generates appropriate sidebar navigation and content rendering for each section.

### Testing Strategy

Tests focus on business logic and model behavior rather than UI rendering:
- `*_test.go` files test core functionality
- Models implement the `tea.Model` interface for testability
- Configuration loading has comprehensive test coverage
- Domain models test data structures and methods

### Key Dependencies

- **Bubbletea**: TUI framework providing Model-Update-View pattern
- **Lipgloss**: Terminal styling and layout
- **Wish**: SSH server framework with middleware support
- **Charm SSH**: SSH server implementation
- Standard library for configuration, logging, and error handling