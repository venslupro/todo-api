# TODO API - Real-time Collaborative TODO System

A scalable and well-designed real-time collaborative TODO list API application built with Go, gRPC, and gRPC-Gateway. The system supports user management, team collaboration, real-time updates, and comprehensive TODO management features.

## 🚀 Features

### Core Features
- ✅ **TODOs CRUD Operations** - Create, Read, Update, Delete TODO items with rich metadata
- ✅ **Real-time Collaboration** - WebSocket-based real-time updates for team members
- ✅ **Team Management** - Create teams, invite members, manage permissions
- ✅ **Media Attachments** - Upload and manage files associated with TODOs
- ✅ **Advanced Filtering & Search** - Multi-criteria filtering and full-text search
- ✅ **Authentication & Authorization** - JWT-based auth with role-based permissions
- ✅ **Activity Logging** - Comprehensive audit trail for user actions
- ✅ **Bulk Operations** - Batch update and delete operations

### Technical Features
- **gRPC & REST APIs** - Dual API interface with gRPC-Gateway
- **PostgreSQL** - Reliable data storage with migrations
- **Redis** - Caching and real-time messaging
- **S3 Storage** - Scalable file storage
- **Kubernetes Ready** - Complete Helm chart for production deployment
- **Health Checks** - Comprehensive monitoring endpoints
- **Security Best Practices** - Password policies, JWT security, and input validation

## 📋 API Overview

### Authentication Service (`auth_service.proto`)
- User registration and login with secure password policies
- JWT token generation and refresh mechanisms
- Password validation with configurable security requirements
- Session management and user context handling

### TODO Service (`todo_service.proto`)
- Complete CRUD operations for TODO items with rich metadata
- Subtask management with parent-child relationships
- Assignment and sharing capabilities across teams
- Status tracking (pending, in-progress, completed)
- Priority management (low, medium, high, critical)
- Bulk operations for batch updates and deletions
- Advanced search and filtering capabilities

### Team Service (`team_service.proto`)
- Team creation, management, and deletion
- Member invitation and role-based permission assignment
- Team-based TODO sharing and collaboration
- Role hierarchy (owner, admin, member, viewer)
- Team activity monitoring

### Media Service (`media_service.proto`)
- File upload and management with S3 storage
- Presigned URL generation for secure file access
- File metadata management and organization
- TODO attachment handling and validation

### Real-time Service (`realtime_service.proto`)
- WebSocket connections for real-time updates
- Live notifications for TODO and team changes
- Online user presence tracking
- Activity stream and event broadcasting

### System Service (`system_service.proto`)
- Health checks and system monitoring
- Metrics collection and performance tracking
- Configuration management and status reporting

## 🛠️ Quick Start

> 📚 **For detailed setup instructions, see the [Development Guide](docs/DEVELOPMENT.md)**

### Prerequisites
- **Go 1.25.5+** - Programming language runtime
- **PostgreSQL 13+** - Primary database for data persistence
- **Redis 6+** - Cache and real-time messaging
- **Docker** (optional) - Containerization for easy deployment
- **AWS CLI** (optional) - For S3 storage configuration

### Development Setup

#### Option 1: Docker Compose (Recommended)
```bash
# Clone the repository
git clone https://github.com/venslupro/todo-api.git
cd todo-api

# Start all services (PostgreSQL, Redis, App)
docker-compose up -d

# Run database migrations
docker-compose exec app go run cmd/server/migrate.go

# Application will be available at:
# HTTP REST API: http://localhost:8080
# gRPC API: localhost:50051
# WebSocket: ws://localhost:8080/ws
```

#### Option 2: Manual Setup
```bash
# Clone the repository
git clone https://github.com/venslupro/todo-api.git
cd todo-api

# Copy and configure environment
cp .env.example .env
# Edit .env with your database and Redis settings

# Install Go dependencies
go mod download

# Run database migrations
go run cmd/server/migrate.go

# Start the application
go run cmd/server/main.go
```

### Production Deployment
See [deployment documentation](docs/DEPLOYMENT.md) for comprehensive Kubernetes deployment and configuration instructions.

## 📚 Documentation

- [Architecture Overview](docs/ARCHITECTURE.md) - System design and architecture
- [Deployment & Configuration Guide](docs/DEPLOYMENT.md) - Complete deployment and configuration instructions
- [Development Guide](docs/DEVELOPMENT.md) - Development setup and guidelines

## 🔧 Configuration

> 📋 **For complete configuration reference, see the [Deployment & Configuration Guide](docs/DEPLOYMENT.md)**

### Environment Variables (.env)

Key configuration options available in `.env`:

#### Database Configuration
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` - PostgreSQL connection
- `DB_MAX_CONNECTIONS`, `DB_MAX_IDLE_CONNS` - Connection pool settings
- `DB_CONN_MAX_LIFETIME`, `DB_CONN_MAX_IDLE_TIME` - Connection lifecycle

#### Authentication & Security
- `JWT_SECRET` - Secret key for JWT token generation
- `ACCESS_TOKEN_EXPIRY`, `REFRESH_TOKEN_EXPIRY` - Token expiration times
- `PASSWORD_MIN_LENGTH`, `PASSWORD_REQUIRE_*` - Password policy settings

#### Server Configuration
- `GRPC_PORT`, `HTTP_PORT` - API server ports
- `ENVIRONMENT` - Runtime environment (development/production)

#### Redis Configuration
- `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD` - Redis connection
- `REDIS_DB` - Redis database selection

#### Storage Configuration
- `STORAGE_TYPE` - Storage backend (s3/local)
- `STORAGE_S3_*` - AWS S3 configuration
- `STORAGE_LOCAL_PATH` - Local storage path

#### Logging Configuration
- `LOG_LEVEL` - Logging verbosity (debug/info/warn/error)
- `LOG_FORMAT` - Log format (json/text)

## 🧪 Testing

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/app/service/...

# Run tests with verbose output
go test -v ./...
```

### Test Coverage

The project includes comprehensive test coverage for:
- Domain models and business logic
- Service layer implementations
- Authentication and authorization
- Database operations and repositories
- Middleware functionality
- Storage implementations

### Code Quality

```bash
# Run security audit
go vet ./...

# Check for security issues
gosec ./...

# Format code
go fmt ./...

# Check for unused dependencies
go mod tidy
```

## 🤝 Contributing

We welcome contributions! Please see our development guidelines for details on:
- Code style and conventions
- Testing requirements
- Pull request process
- Issue reporting

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- Built with Go and modern web technologies
- Inspired by collaborative productivity tools
- Thanks to the open-source community for excellent libraries and tools

Run the complete test suite:
```bash
go test ./... -v
```

## 📊 Monitoring

Health check endpoints:
- `GET /health` - Application health status
- `GET /metrics` - Prometheus metrics (if enabled)

## 🤝 Contributing

Please read our development guidelines in the [development documentation](docs/DEVELOPMENT.md).

## 📄 License

MIT License - see LICENSE file for details.