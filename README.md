# 1337b04rd

1337B04RD - Anonymous Imageboard
An anonymous imageboard written in Go, inspired by classic textboards and imageboards. Users can create posts with images, comment on posts, and interact without registration.
## Features

- **Anonymous posting** - No user registration required
- **Image uploads** - Posts can include images stored in S3-compatible storage
- **Auto-expiring posts** - Posts are automatically archived based on activity
- **Unique avatars** - Each user gets a unique avatar from Rick and Morty API
- **Session management** - Cookie-based sessions for user identification
- **Real-time comments** - Users can reply to posts and other comments
- **Archive system** - View old posts that have been moved from the main catalog


Architecture
The project follows Hexagonal Architecture (Ports and Adapters pattern):

┌─────────────────────────────────────────────────────────┐
│                   User Interface                        │
│              (HTTP Handlers, Templates)                 │
├─────────────────────────────────────────────────────────┤
│                  Domain Layer                           │
│               (Business Logic)                          │
├─────────────────────────────────────────────────────────┤
│                Infrastructure                           │
│        (PostgreSQL, S3, Rick & Morty API)               │
└─────────────────────────────────────────────────────────┘


## Tech Stack

- **Backend**: Go (standard library only, except DB driver)
- **Database**: PostgreSQL
- **Storage**: S3-compatible (MinIO)
- **Frontend**: HTML templates with vanilla JavaScript
- **External API**: Rick and Morty API for avatars
- **Logging**: Go's `log/slog` package


## Prerequisites

- Go 1.21+
- PostgreSQL
- MinIO or S3-compatible storage
- Internet connection (for Rick & Morty API)


## Installation

1. docker:
```bash
docker-compose up --build

```


Development Notes

Posts and comments support image attachments
Images are stored in separate S3 buckets
User avatars are fetched from Rick and Morty API
Sessions use secure HTTP cookies
All user interactions are logged using slog

## Troubleshooting

### Common Issues

1. **Database connection failed**: Check PostgreSQL is running and DATABASE_URL is correct
2. **S3 upload failed**: Verify MinIO is running and credentials are correct
3. **Avatar loading failed**: Check internet connection for Rick & Morty API
4. **Session issues**: Clear browser cookies and try again


Error Handling

Graceful error recovery without panics
Appropriate HTTP status codes
User-friendly error pages
Comprehensive logging of errors

Security Considerations

Input validation and sanitization
Secure cookie configuration
File upload restrictions
SQL injection prevention
XSS protection in templates

Performance

Database connection pooling
Efficient image serving
Template caching
Goroutine management for concurrent operations