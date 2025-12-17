# Project Dependencies

This document lists all dependencies used in the BCV API project.

## Direct Dependencies

### github.com/PuerkitoBio/goquery v1.8.1
- **Purpose**: HTML parsing and DOM manipulation (similar to jQuery)
- **Usage**: Used to scrape and parse HTML content from the BCV website
- **Location**: `internal/service/bcv_service.go`

### github.com/gorilla/mux v1.8.1
- **Purpose**: HTTP router and URL matcher
- **Usage**: Used for routing HTTP requests to appropriate handlers
- **Location**: `cmd/server/main.go`

### golang.org/x/text v0.14.0
- **Purpose**: Text processing utilities
- **Usage**: Used for proper case conversion (replaces deprecated `strings.Title`)
- **Location**: `internal/service/bcv_service.go`

## Indirect Dependencies

### github.com/andybalholm/cascadia v1.3.1
- **Purpose**: CSS selector library
- **Usage**: Required by goquery for CSS selector parsing
- **Dependency of**: `github.com/PuerkitoBio/goquery`

### golang.org/x/net v0.17.0
- **Purpose**: Extended networking utilities
- **Usage**: Required by goquery for HTML parsing
- **Dependency of**: `github.com/PuerkitoBio/goquery`

## Standard Library Packages Used

- `crypto/tls` - TLS configuration for HTTPS requests
- `encoding/json` - JSON encoding/decoding
- `fmt` - String formatting and error messages
- `io` - I/O operations
- `log` - Logging functionality
- `net/http` - HTTP client and server
- `os` - Operating system interface (environment variables)
- `regexp` - Regular expressions
- `strconv` - String conversions
- `strings` - String manipulation
- `time` - Time operations

## Installation

To install all dependencies:

```bash
go mod download
go mod tidy
```

Or using Make:

```bash
make deps
```

## Version Information

- **Go Version**: 1.21 or higher
- **Module**: bcv-api

