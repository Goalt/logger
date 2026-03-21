# logger

A structured logging library for Go applications with Sentry, Hawk, and Telegram integration support.

## Features

- **Structured Logging**: JSON-formatted logs with contextual fields
- **Log Levels**: Support for Info, Warn, and Error levels
- **Context Support**: Extract and log fields from context (user_id, chat_id, req_id, user_name)
- **Sentry Integration**: Optional integration with Sentry for error tracking
- **Hawk Integration**: Optional integration with Hawk.so for error monitoring
- **Telegram Integration**: Optional integration with Telegram Bot API for notifications
- **Trace Level Filtering**: Control minimum log level for sending to Sentry/Hawk/Telegram via constructor parameter
- **Caller Information**: Automatically includes file and line number in logs
- **Flexible Configuration**: Configurable log level, environment, and output

## Installation

```bash
go get github.com/Goalt/logger
```

## Usage

### Basic Usage

```go
package main

import (
    "context"
    "os"
    
    "github.com/Goalt/logger/internal/logger"
)

func main() {
    // Create a new logger with trace level "info"
    l := logger.New("production", "info", "v1.0.0", os.Stdout, "info")
    
    ctx := context.Background()
    
    // Log messages
    l.Infof(ctx, "Application started")
    l.Warnf(ctx, "Warning: %s", "something happened")
    l.Errorf(ctx, "Error occurred: %s", "details")
}
```

### With Context Fields

```go
// Add context fields
ctx = context.WithValue(ctx, logger.UserIDField, "user123")
ctx = context.WithValue(ctx, logger.ChatIDField, "chat456")
ctx = context.WithValue(ctx, logger.ReqID, "req789")
ctx = context.WithValue(ctx, logger.UserName, "john_doe")

l.Infof(ctx, "User action performed")
```

### With Prefix and Error

```go
// Add a prefix to all log messages
appLogger := l.WithPrefix("component", "auth-service")

// Log with error context
appLogger.WithError(err).Errorf(ctx, "Failed to authenticate user")
```

### Sentry Integration

```go
import "time"

// Initialize Sentry
cleanup, err := logger.InitSentry("https://your-sentry-dsn@sentry.io/project", 5*time.Second)
if err != nil {
    log.Fatal(err)
}
defer cleanup()

// Logs will now also be sent to Sentry
l.Errorf(ctx, "Critical error occurred")
```

### Hawk Integration

```go
// Initialize Hawk
cleanup, err := logger.InitHawk("your-hawk-token", "hawk.so")
if err != nil {
    log.Fatal(err)
}
defer cleanup()

// Logs will now also be sent to Hawk
l.Errorf(ctx, "Critical error occurred")
```

### Telegram Integration

```go
// Initialize Telegram
cleanup, err := logger.InitTelegram("your-bot-token", "your-chat-id")
if err != nil {
    log.Fatal(err)
}
defer cleanup()

// Logs will now also be sent as Telegram messages
l.Errorf(ctx, "Critical error occurred")
```

### Using Sentry, Hawk, and Telegram Together

```go
import "time"

// Initialize Sentry, Hawk, and Telegram
sentryCleanup, err := logger.InitSentry("https://your-sentry-dsn@sentry.io/project", 5*time.Second)
if err != nil {
    log.Fatal(err)
}
defer sentryCleanup()

hawkCleanup, err := logger.InitHawk("your-hawk-token", "hawk.so")
if err != nil {
    log.Fatal(err)
}
defer hawkCleanup()

telegramCleanup, err := logger.InitTelegram("your-bot-token", "your-chat-id")
if err != nil {
    log.Fatal(err)
}
defer telegramCleanup()

// Logs will now be sent to Sentry, Hawk, and Telegram
l.Errorf(ctx, "Critical error occurred")
```

## Log Levels

- `"info"` - Info level and above
- `"warn"` - Warning level and above
- `"error"` - Error level only

Default: `"info"`

## Trace Level

The `traceLevel` parameter in the `New()` constructor controls the minimum log level for sending logs to external monitoring services (Sentry, Hawk, and Telegram). This allows you to filter which logs are sent to these services while still logging everything locally.

- `traceLevel="info"` - Send all logs (info, warn, error) to Sentry/Hawk/Telegram (default)
- `traceLevel="warn"` - Send only warn and error logs to Sentry/Hawk/Telegram
- `traceLevel="error"` - Send only error logs to Sentry/Hawk/Telegram

**Example:**

```go
// Only send errors to Sentry/Hawk/Telegram, but log everything locally
l := logger.New("production", "info", "v1.0.0", os.Stdout, "error")

// Your application will log info/warn/error locally,
// but only errors will be sent to Sentry/Hawk/Telegram
l.Infof(ctx, "This is logged locally only")
l.Warnf(ctx, "This is also logged locally only")
l.Errorf(ctx, "This is logged locally AND sent to Sentry/Hawk/Telegram")
```

If `traceLevel` is empty or contains an invalid value, it defaults to `"info"`, meaning all logs will be sent to external services (when configured).

## Log Format

Logs are output in JSON format with the following fields:

```json
{
  "env": "production",
  "release_version": "v1.0.0",
  "level": "info",
  "msg": "Application started",
  "func": "/path/to/file.go:42",
  "time": "2026-01-23T19:43:53Z",
  "user_id": "user123",
  "chat_id": "chat456",
  "req_id": "req789",
  "user_name": "john_doe"
}
```

## API

### Logger Interface

```go
type Logger interface {
    Infof(ctx context.Context, format string, args ...any)
    Warnf(ctx context.Context, format string, args ...any)
    Errorf(ctx context.Context, format string, args ...any)
    WithPrefix(k, v string) Logger
    WithError(err error) Logger
}
```

### Functions

- `New(env string, level string, releaseVersion string, output io.Writer, traceLevel string) *logger` - Create a new logger instance
- `InitSentry(dsn string, flushTime time.Duration) (func(), error)` - Initialize Sentry integration
- `InitHawk(token string, domain string) (func(), error)` - Initialize Hawk integration
- `InitTelegram(botToken string, chatID string) (func(), error)` - Initialize Telegram integration

### Context Fields

- `UserIDField` - User ID from context
- `ChatIDField` - Chat ID from context
- `ReqID` - Request ID from context
- `UserName` - User name from context

## License

MIT