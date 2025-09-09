# User Microservice

A production-grade user microservice for social applications, built with Go, GraphQL, and REST API support. This microservice is designed to handle billions of users with high performance and scalability.

## Features

- **User Management**
  - Registration and authentication
  - Profile management
  - Role-based access control
  - User verification
  - Account activation/deactivation

- **API Support**
  - GraphQL API for flexible queries
  - REST API for traditional access
  - JWT-based authentication

- **Performance Optimizations**
  - Redis caching for frequently accessed data
  - Database connection pooling
  - Efficient pagination for large datasets
  - Search optimization

- **Production-Ready**
  - Graceful shutdown
  - Structured logging
  - Environment-based configuration
  - Database migrations

## Architecture

The microservice follows a clean architecture pattern with the following layers:

1. **Domain Layer**
   - Models: Core business entities
   - Repositories: Data access interfaces
   - Services: Business logic interfaces

2. **Application Layer**
   - Service implementations
   - Business logic orchestration

3. **Infrastructure Layer**
   - Persistence: Database implementations
   - Auth: JWT service
   - Cache: Redis implementation

4. **API Layer**
   - REST: HTTP handlers
   - GraphQL: Schema and resolvers

## Directory Structure

```
/
├── cmd/
│   └── server/            # Application entry point
├── internal/
│   ├── domain/
│   │   ├── model/         # Domain models
│   │   ├── repository/    # Repository interfaces
│   │   └── service/       # Service interfaces
│   ├── application/       # Service implementations
│   ├── infrastructure/
│   │   ├── auth/          # Authentication services
│   │   ├── cache/         # Caching services
│   │   └── persistence/   # Database implementations
│   └── api/
│       ├── rest/          # REST API handlers
│       └── graphql/       # GraphQL schema and resolvers
├── migrations/            # Database migrations
└── tests/                 # Integration and unit tests
```

## Prerequisites

- Go 1.16+
- PostgreSQL
- Redis

## Environment Variables

Create a `.env` file in the root directory with the following variables:

```
# Server
PORT=8080
ENVIRONMENT=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=user_service
DB_SSL_MODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRATION=24h
```

## Getting Started

### Installation

1. Clone the repository

```bash
git clone https://github.com/yourusername/user-microservice.git
cd user-microservice
```

2. Install dependencies

```bash
go mod download
```

3. Run database migrations

```bash
go run cmd/server/main.go migrate
```

4. Start the server

```bash
go run cmd/server/main.go
```

## API Documentation

### GraphQL API

The GraphQL playground is available at `/graphql/playground` when the server is running.

Example queries:

```graphql
# Register a new user
mutation {
  registerUser(input: {
    email: "user@example.com",
    username: "username",
    password: "password",
    firstName: "John",
    lastName: "Doe"
  }) {
    id
    email
    username
  }
}

# Login
mutation {
  login(input: {
    emailOrUsername: "user@example.com",
    password: "password"
  }) {
    token
    user {
      id
      email
      username
    }
  }
}
```

### REST API

#### Authentication

- **Register**: `POST /api/v1/users/register`
- **Login**: `POST /api/v1/users/login`

#### User Management

- **Get Current User**: `GET /api/v1/users/me`
- **Update Profile**: `PUT /api/v1/users/profile`
- **Update Password**: `PUT /api/v1/users/password`
- **Get User**: `GET /api/v1/users/:id`
- **List Users**: `GET /api/v1/users?offset=0&limit=10`
- **Search Users**: `GET /api/v1/users/search?q=query&offset=0&limit=10`

#### Admin Operations

- **Verify User**: `PUT /api/v1/admin/users/:id/verify`
- **Deactivate User**: `PUT /api/v1/admin/users/:id/deactivate`
- **Activate User**: `PUT /api/v1/admin/users/:id/activate`
- **Set User Role**: `PUT /api/v1/admin/users/:id/role`

## Testing

Run the tests with:

```bash
go test ./...
```

## Performance Considerations

- The service uses connection pooling for database connections
- Redis caching is implemented for frequently accessed user data
- Pagination is implemented for listing and searching users
- Indexes are created on frequently queried fields

## Scaling

This microservice is designed to be horizontally scalable:

- Stateless design allows running multiple instances behind a load balancer
- Redis can be configured as a cluster for caching at scale
- Database read replicas can be added for read-heavy workloads
- Sharding strategies can be implemented for extremely large user bases

## Security

- Passwords are hashed using bcrypt
- JWT tokens are used for authentication
- Role-based access control for admin operations
- Input validation for all API endpoints

## License

MIT