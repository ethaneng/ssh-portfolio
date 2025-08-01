package data

import (
	"ssh-portfolio/internal/domain"
	"time"
)

// LoadSamplePortfolio returns sample portfolio data for development/demo
func LoadSamplePortfolio() *domain.PortfolioData {
	return &domain.PortfolioData{
		Profile: domain.Profile{
			Name:     "John Developer",
			Title:    "Senior Full-Stack Engineer",
			Email:    "john.developer@example.com",
			Location: "San Francisco, CA",
			Bio: `Passionate full-stack developer with 8+ years of experience building scalable web applications and distributed systems. I love creating elegant solutions to complex problems and mentoring junior developers.

I specialize in Go, React, and cloud infrastructure, with a strong focus on performance, reliability, and user experience. When I'm not coding, you can find me hiking, playing guitar, or contributing to open source projects.`,
			Skills: []string{
				"Go", "TypeScript", "React", "Node.js", "Python",
				"PostgreSQL", "Redis", "Docker", "Kubernetes",
				"AWS", "GCP", "Terraform", "GraphQL", "REST APIs",
				"Microservices", "System Design", "DevOps",
			},
			Interests: []string{
				"Open Source Software",
				"Distributed Systems",
				"Developer Tools",
				"Machine Learning",
				"Photography",
				"Hiking",
				"Music Production",
			},
			Languages: []string{
				"English (Native)",
				"Spanish (Conversational)",
				"Portuguese (Basic)",
			},
			Certifications: []string{
				"AWS Solutions Architect Professional",
				"Kubernetes Administrator (CKA)",
				"Google Cloud Professional Developer",
			},
			UpdatedAt: time.Now(),
		},
		Experience: []domain.Experience{
			{
				ID:       "senior-eng-techcorp",
				Company:  "TechCorp Industries",
				Position: "Senior Full-Stack Engineer",
				Location: "San Francisco, CA",
				StartDate: time.Date(2021, 3, 1, 0, 0, 0, 0, time.UTC),
				Current:  true,
				Description: `Lead development of core platform services serving 2M+ users. Architect and implement scalable microservices using Go and React. Mentor junior developers and drive technical decisions across multiple teams.`,
				Achievements: []string{
					"Reduced API response time by 60% through query optimization and caching",
					"Led migration from monolith to microservices, improving deployment velocity by 4x",
					"Mentored 5 junior developers, with 3 receiving promotions within 18 months",
					"Designed and implemented real-time notification system handling 100k+ messages/day",
					"Established code review practices that reduced production bugs by 40%",
				},
				Technologies: []string{
					"Go", "React", "TypeScript", "PostgreSQL", "Redis",
					"Docker", "Kubernetes", "AWS", "GraphQL", "gRPC",
				},
			},
			{
				ID:       "fullstack-dev-startup",
				Company:  "Innovative Startup Inc",
				Position: "Full-Stack Developer",
				Location: "Remote",
				StartDate: time.Date(2019, 6, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   &[]time.Time{time.Date(2021, 2, 28, 0, 0, 0, 0, time.UTC)}[0],
				Current:  false,
				Description: `Built customer-facing web applications from the ground up. Collaborated directly with product and design teams to deliver features that improved user engagement by 150%.`,
				Achievements: []string{
					"Developed responsive dashboard used by 50k+ daily active users",
					"Implemented OAuth2 authentication system with multiple providers",
					"Built CI/CD pipeline reducing deployment time from 2 hours to 15 minutes",
					"Created automated testing suite with 85% code coverage",
				},
				Technologies: []string{
					"Node.js", "React", "MongoDB", "Express.js", "AWS",
					"Jest", "Cypress", "GitHub Actions", "Terraform",
				},
			},
			{
				ID:       "software-dev-enterprise",
				Company:  "Enterprise Solutions Ltd",
				Position: "Software Developer",
				Location: "Austin, TX",
				StartDate: time.Date(2017, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   &[]time.Time{time.Date(2019, 5, 31, 0, 0, 0, 0, time.UTC)}[0],
				Current:  false,
				Description: `Developed internal business applications and APIs. Worked on legacy system modernization and database optimization projects.`,
				Achievements: []string{
					"Modernized legacy Java application, improving performance by 3x",
					"Designed REST API used by 15+ internal applications",
					"Reduced database query time by 80% through index optimization",
				},
				Technologies: []string{
					"Java", "Spring Boot", "MySQL", "REST APIs",
					"Maven", "Jenkins", "Docker",
				},
			},
		},
		Projects: []domain.Project{
			{
				ID:   "tui-portfolio",
				Name: "SSH TUI Portfolio",
				Description: "Interactive terminal-based portfolio accessible via SSH",
				LongDescription: `A unique portfolio application built with Go and Charm's TUI libraries. Users can SSH directly into the portfolio to explore my work experience, projects, and skills in an interactive terminal interface.

Features include smooth navigation, responsive design, and a clean terminal aesthetic inspired by developer tools.`,
				Technologies: []string{"Go", "Bubbletea", "Lipgloss", "Wish", "SSH"},
				GitHubURL:    "https://github.com/johndeveloper/ssh-portfolio",
				Status:       "active",
				StartDate:    time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
				Highlights: []string{
					"SSH-accessible portfolio with real terminal interaction",
					"Built with Charm's TUI ecosystem for authentic terminal feel",
					"Responsive layout adapting to different terminal sizes",
					"Interactive navigation with vim-style keybindings",
				},
				Category: "cli",
			},
			{
				ID:   "realtime-chat",
				Name: "Realtime Chat Platform",
				Description: "Scalable chat application with WebSocket support",
				LongDescription: `High-performance chat platform supporting real-time messaging, file sharing, and video calls. Built with Go backend and React frontend, designed to handle thousands of concurrent users.

The system uses WebSockets for real-time communication, Redis for session management, and PostgreSQL for message persistence.`,
				Technologies: []string{"Go", "React", "WebSocket", "Redis", "PostgreSQL", "Docker"},
				GitHubURL:    "https://github.com/johndeveloper/realtime-chat",
				LiveURL:      "https://chat.johndeveloper.dev",
				Status:       "completed",
				StartDate:    time.Date(2023, 8, 1, 0, 0, 0, 0, time.UTC),
				EndDate:      &[]time.Time{time.Date(2023, 12, 15, 0, 0, 0, 0, time.UTC)}[0],
				Highlights: []string{
					"Supports 10k+ concurrent WebSocket connections",
					"Real-time message delivery with 99.9% uptime",
					"End-to-end encrypted messaging",
					"Integrated video calling with WebRTC",
				},
				Category: "web",
			},
			{
				ID:   "api-gateway",
				Name: "Microservices API Gateway",
				Description: "High-performance API gateway for microservices architecture",
				LongDescription: `Custom-built API gateway designed for high-throughput microservices environments. Features include load balancing, circuit breakers, rate limiting, and comprehensive metrics collection.

Handles 50k+ requests per second with sub-5ms latency. Built with Go for maximum performance and reliability.`,
				Technologies: []string{"Go", "gRPC", "Prometheus", "Grafana", "Docker", "Kubernetes"},
				GitHubURL:    "https://github.com/johndeveloper/api-gateway",
				Status:       "completed",
				StartDate:    time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC),
				EndDate:      &[]time.Time{time.Date(2023, 7, 30, 0, 0, 0, 0, time.UTC)}[0],
				Highlights: []string{
					"Handles 50k+ RPS with <5ms latency",
					"Built-in circuit breaker and rate limiting",
					"Comprehensive metrics and monitoring",
					"Zero-downtime deployments",
				},
				Category: "backend",
			},
			{
				ID:   "dev-tools-cli",
				Name: "Developer Productivity CLI",
				Description: "Command-line tool for common development workflows",
				LongDescription: `A comprehensive CLI tool that streamlines common development tasks like project scaffolding, code formatting, testing, and deployment. Supports multiple programming languages and integrates with popular development tools.

Features include interactive prompts, customizable templates, and plugin architecture for extensibility.`,
				Technologies: []string{"Go", "Cobra", "Viper", "Git", "Docker"},
				GitHubURL:    "https://github.com/johndeveloper/dev-tools-cli",
				Status:       "active",
				StartDate:    time.Date(2022, 10, 1, 0, 0, 0, 0, time.UTC),
				Highlights: []string{
					"Downloaded 10k+ times across GitHub and package managers",
					"Supports 5+ programming languages",
					"Plugin architecture for custom workflows",
					"Interactive project scaffolding",
				},
				Category: "cli",
			},
		},
		Contact: domain.Contact{
			Email:    "john.developer@example.com",
			Location: "San Francisco, CA",
			Website:  "https://johndeveloper.dev",
			SocialLinks: map[string]string{
				"GitHub":   "https://github.com/johndeveloper",
				"LinkedIn": "https://linkedin.com/in/johndeveloper",
				"Twitter":  "https://twitter.com/johndeveloper",
				"Blog":     "https://blog.johndeveloper.dev",
			},
			PreferredContact: "email",
			Availability:     "Open to new opportunities • Available for freelance projects • Open source contributions welcome",
		},
		LastUpdated: time.Now(),
	}
}