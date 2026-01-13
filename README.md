# SprintIQ

A comprehensive sprint management and developer analytics platform that tracks team performance, analyzes sprint outcomes, and provides detailed developer insights.

## Features

### Sprint Management
- Track sprint progress across multiple tools (GitHub, Jira, Slack, Docs)
- Calculate sprint completion scores
- Analyze what went well and what didn't
- Identify bottlenecks and delays
- Provide actionable insights for improvement

### Developer Analytics
- Track individual developer contributions
- Monitor project involvement
- Track tech debt resolution
- Count product tasks completed
- Generate annual developer summaries

## Tech Stack

### Backend
- Go 1.21+
- Gin (HTTP web framework)
- GORM (ORM)
- PostgreSQL
- Integration APIs for GitHub, Jira, Slack, Google Docs

### Frontend
- React with Vite
- TypeScript
- Tailwind CSS
- Modern UI components

## Project Structure

```
SprintIQ/
├── backend/          # Go/Gin API
├── frontend/         # React application
├── shared/           # Shared types and utilities
└── docs/             # Documentation
```

## Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL 12+
- Node.js 18+ (for frontend)
- npm or yarn

### Installation

1. Set up backend:
```bash
cd backend
go mod download
cp .env.example .env
# Edit .env with your configuration
go run main.go
```

2. Set up frontend:
```bash
cd frontend
npm install
npm run dev
```

3. Set up PostgreSQL database:
```bash
createdb sprintiq
```

4. The backend will automatically run migrations on startup

## Integrations

- **GitHub**: Track PRs, commits, code reviews
- **Jira**: Track tickets, sprint planning, task completion
- **Slack**: Track communication, standups, discussions
- **Google Docs/Confluence**: Track documentation updates

## License

MIT

