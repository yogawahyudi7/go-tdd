# Go TDD API Project

This project demonstrates Test Driven Development (TDD) with Go, Echo, and GORM.

## Setup

```bash
# Install dependencies
go mod tidy

# Run tests
go test ./...

# Run specific package tests
go test ./models
go test ./repository
go test ./handlers
```

## Project Structure

```
go-tdd/
├── models/           # Data models with GORM
├── repository/       # Data access layer
├── handlers/         # HTTP handlers (Echo)
├── tests/           # Integration tests
├── main.go          # Application entry point
└── go.mod           # Go module file
```

## TDD Workflow

1. **RED**: Write a failing test
2. **GREEN**: Write minimal code to pass the test
3. **REFACTOR**: Improve code while keeping tests green

## Running the Application

```bash
go run main.go
```

## Testing Commands

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests in verbose mode
go test -v ./...
```

## Development Notes

- Using SQLite for simplicity in tests (in-memory database)
- Following TDD principles throughout development
- Each feature starts with a test first