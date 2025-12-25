# User Personalization Engine

An adaptive AI response system that learns individual user preferences and automatically adjusts LLM responses to match those preferences.

## Setup

1. **Prerequisites**
   - Go 1.21 or higher
   - PostgreSQL database
   - Google OAuth credentials
   - Gemini API key

2. **Environment Configuration**
   ```bash
   cp .env.example .env
   # Edit .env with your actual configuration values
   ```

3. **Database Setup**
   ```bash
   # Create PostgreSQL database
   createdb personalization_engine
   ```

4. **Install Dependencies**
   ```bash
   go mod tidy
   ```

5. **Run Migrations**
   Migrations run automatically when the server starts.

6. **Start the Server**
   ```bash
   go run cmd/server/main.go
   ```

## Project Structure

```
├── cmd/
│   └── server/          # Application entrypoint
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connection and migrations
│   ├── models/          # Data models
│   └── server/          # HTTP server setup
├── pkg/                 # Public packages (future use)
└── .env.example         # Environment configuration template
```

## API Endpoints

- `GET /health` - Health check endpoint

Additional endpoints will be added as development progresses.

## Development

The application follows Go best practices with a clean architecture:
- `cmd/` - Application entry points
- `internal/` - Private application code
- `pkg/` - Public packages that can be imported by other projects