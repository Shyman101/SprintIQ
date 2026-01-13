# SprintIQ Backend

Go backend API for SprintIQ sprint management and developer analytics platform.

## Tech Stack

- **Go 1.21+**
- **Gin** - HTTP web framework
- **GORM** - ORM for database operations
- **PostgreSQL** - Database
- **Integration libraries** for GitHub, Jira, Slack

## Setup

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12+
- Git

### Installation

1. Install dependencies:
```bash
go mod download
```

2. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your configuration
```

3. Set up PostgreSQL database:
```bash
createdb sprintiq
```

4. Run the application:
```bash
go run main.go
```

Or build and run:
```bash
go build -o sprintiq main.go
./sprintiq
```

## API Endpoints

### Sprints
- `GET /api/sprints` - Get all sprints
- `GET /api/sprints/:id` - Get sprint by ID
- `POST /api/sprints` - Create new sprint
- `PUT /api/sprints/:id` - Update sprint
- `DELETE /api/sprints/:id` - Delete sprint
- `POST /api/sprints/:id/analyze` - Analyze sprint and generate insights

### Developers
- `GET /api/developers` - Get all developers
- `GET /api/developers/:id` - Get developer by ID
- `POST /api/developers` - Create new developer
- `PUT /api/developers/:id` - Update developer
- `GET /api/developers/:id/summary?year=2024` - Get developer annual summary

### Integrations
- `POST /api/integrations/github/connect` - Connect GitHub
- `POST /api/integrations/jira/connect` - Connect Jira
- `POST /api/integrations/slack/connect` - Connect Slack
- `GET /api/integrations/status?team_id=xxx` - Get integration status

### Analytics
- `GET /api/analytics/sprint/:id` - Get sprint analytics
- `GET /api/analytics/developer/:id` - Get developer analytics

## Project Structure

```
backend/
├── main.go                 # Application entry point
├── internal/
│   ├── config/            # Configuration management
│   ├── database/          # Database connection and migrations
│   ├── handlers/          # HTTP request handlers
│   ├── middleware/        # HTTP middleware
│   ├── models/            # Database models
│   └── services/          # Business logic services
│       ├── analytics.go   # Sprint and developer analytics
│       └── integrations.go # Integration services
└── .env.example           # Environment variables template
```

## Development

Run in development mode:
```bash
GIN_MODE=debug go run main.go
```

Run tests:
```bash
go test ./...
```

## License

MIT

