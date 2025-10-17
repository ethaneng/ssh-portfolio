package data

import (
	"ssh-portfolio/internal/domain"
	"time"
)

// LoadSamplePortfolio returns sample portfolio data for development/demo
func LoadSamplePortfolio() *domain.PortfolioData {
	return &domain.PortfolioData{
		Profile: domain.Profile{
			Name:     "Ethan Eng",
			Title:    "Full-Stack Engineer",
			Email:    "ethaneng01@outlook.com",
			Location: "Perth, Western Australia",
			Bio: `Passionate full-stack developer with years of experience building scalable web applications with incredible UI/UX. I love being able to contruct elegant solutions to complex business problems in a way that provides the end-user with an engaging and immersive experience. I'm not only a techie. I also love working within collarborative teams and mentoring junior developers.

My tools of choice are Typescript and React, though I have experience working in .NET, Angular, Vue and Laravel codebases too! I'm well versed in cloud computing and infrastructure, having multiple projects and certification with both AWS and Azure. When I'm not coding, you can find me on the volleyball court competing as a player and mentoring as a coach.`,
			Skills: []string{
				"TypeScript", "React", "Node.js", "Next.js", ".NET", "SQL", "REST Api's", "Redis", "Docker",
				"AWS", "Git", "System Design", "DevOps",
			},
			Interests: []string{
				"Fullstack Development",
				"Developer Tools",
				"Virtual/Augmented Reality",
				"Machine Learning",
				"Volleyball",
				"Language Learning",
			},
			Languages: []string{
				"English (Native)",
				"Japanese (Basic)",
			},
			Certifications: []string{
				"AWS DevOps Engineer Professional",
				"AWS Developer Associate",
				"AWS AI Practitioner",
				"AWS Cloud Practitioner",
			},
			UpdatedAt: time.Now(),
		},
		Experience: []domain.Experience{
			{
				ID:          "tech-lead-capricorn",
				Company:     "Capricorn Society (Contractor)",
				Position:    "Tech Lead / Full Stack Engineer",
				Location:    "Perth, Western Australia / New Zealand",
				StartDate:   time.Date(2023, 12, 1, 0, 0, 0, 0, time.UTC),
				Current:     true,
				Description: `Lead Support Engineer and later Tech Lead for the Capricorn EziParts application, serving a user base primarily located in New Zealand. Initially contracted to refactor and stabilize the legacy platform, I became the sole engineer responsible for end-to-end feature delivery, critical bug fixes, and direct stakeholder engagement. Managed AWS infrastructure, optimized database performance, and implemented new front-end features. As the team grew, I co-led a major re-architecture, transitioning from a Laravel/Vue/AWS stack to a modern React/.NET/Azure platform. Drove technical decisions, mentored new team members, and ensured a smooth migration while continuously improving system reliability, scalability, and user experience.`,
				Achievements: []string{
					"Reduced API response time by 60% through query optimization and caching",
					"Decreased database size from ~9 million to ~2 million rows by optimizing data retention and archiving strategies",
					"Solely maintained and enhanced the EziParts platform during critical support periods, resolving high-priority incidents and collaborating directly with stakeholders and end users",
					"Co-led the successful migration from a Laravel/Vue/AWS stack to a React/.NET/Azure architecture, improving maintainability and scalability",
					"Designed and implemented new AWS infrastructure, database procedures, and front-end features to support evolving business needs",
					"Facilitated ETL processes and data warehouse integration to improve reporting and analytics capabilities",
					"Mentored and onboarded new engineers, helping to establish best practices and support team growth",

					"Mentored a new intern and helped onboard several other mid-level engineers, fostering a collaborative and supportive team environment",
				},
				Technologies: []string{
					"AWS", "Azure", "Laravel", "Vue", "React", ".NET",
					"SQL", "ETL", "Data Warehouse", "Vite",
				},
			},
			{
				ID:          "frontend-gap-minderoo",
				Company:     "Minderoo Foundation (Walk Free Initiative)",
				Position:    "Frontend Engineer / Full Stack Developer",
				Location:    "Perth, Western Australia (Remote/Hybrid)",
				StartDate:   time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
				Current:     false,
				Description: `Core frontend developer for the Governance Assessment Platform (GAP) 2.0, a data-driven application supporting the Walk Free initiative's mission to track and improve government action against modern slavery worldwide. As part of a small, agile team, I was the primary owner and contributor for the React-based frontend, responsible for initializing the codebase, implementing complex data visualizations, and integrating with a .NET EF Core backend. The platform enables researchers and partner organizations to monitor, analyze, and report on government progress using a robust relational database and Excel import/export features. Collaborated closely with in-house designers (Figma) and backend engineers to deliver a modern, maintainable, and user-friendly application.`,
				Achievements: []string{
					"Spearheaded the initialization and architecture of the React frontend, establishing best practices and reusable component patterns",
					"Served as the primary contributor for all major frontend features, including complex data tables, visualizations, and Excel import/export functionality",
					"Integrated TanStack Query for efficient data fetching and state management, improving frontend performance and maintainability",
					"Collaborated with backend engineers to design and implement seamless API integrations with a .NET EF Core backend and AWS infrastructure",
					"Worked closely with in-house designers to translate Figma designs into responsive, accessible, and visually consistent UI components",
					"Enabled researchers and partners to efficiently track, analyze, and export government compliance data across multiple years and countries",
					"Contributed to a successful migration from a legacy system, significantly improving user experience and data reliability for global stakeholders",
				},
				Technologies: []string{
					"React", "TanStack Query", "Tailwind CSS", ".NET", "EF Core",
					"AWS", "SQL", "Excel Import/Export", "Figma", "Jest",
				},
			},
			{
				ID:          "software-dev-enterprise",
				Company:     "Enterprise Solutions Ltd",
				Position:    "Software Developer",
				Location:    "Austin, TX",
				StartDate:   time.Date(2017, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:     &[]time.Time{time.Date(2019, 5, 31, 0, 0, 0, 0, time.UTC)}[0],
				Current:     false,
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
				ID:          "tui-portfolio",
				Name:        "SSH TUI Portfolio",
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
				ID:          "realtime-chat",
				Name:        "Realtime Chat Platform",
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
				ID:          "api-gateway",
				Name:        "Microservices API Gateway",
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
				ID:          "dev-tools-cli",
				Name:        "Developer Productivity CLI",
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
