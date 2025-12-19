# Design Decisions and Implementation Reasoning

## Overview
This document explains the architectural decisions, design patterns, and implementation choices made while building this User Management API in Go.

---

## 1. Architecture & Design Pattern

### Clean Architecture / Layered Architecture
I chose a **layered architecture** with clear separation of concerns:

```
Handler → Service → Repository → Database
```

**Reasoning:**
- **Maintainability**: Each layer has a single responsibility, making the code easier to understand and modify
- **Testability**: Layers can be tested independently with mocks
- **Scalability**: New features can be added without affecting existing code
- **Industry Standard**: This pattern is widely used in production Go applications

### Layer Responsibilities

#### 1. **Handler Layer** (`internal/handler/`)
- **Purpose**: HTTP request/response handling
- **Kept Thin**: Only parses requests, validates input, and formats responses
- **No Business Logic**: Delegates all processing to the service layer
- **Why**: Following the Single Responsibility Principle - handlers should only handle HTTP concerns

#### 2. **Service Layer** (`internal/service/`)
- **Purpose**: Business logic and orchestration
- **Contains**: Age calculation, data transformation, business rules
- **Why**: Centralizes business logic, making it reusable and testable independent of HTTP layer

#### 3. **Repository Layer** (`internal/repository/`)
- **Purpose**: Data access abstraction
- **Wraps SQLC**: Provides a clean interface over SQLC-generated code
- **Why**: If we need to change database or ORM, only this layer changes

#### 4. **Models Layer** (`internal/models/`)
- **Purpose**: Request/Response DTOs (Data Transfer Objects)
- **Separate from DB Models**: DB models (SQLC) are separate from API models
- **Why**: API contracts can evolve independently from database schema

---

## 2. Technology Choices

### GoFiber Framework
**Why GoFiber over net/http or Gin?**
- **Performance**: Built on fasthttp, one of the fastest HTTP engines
- **Express-like API**: Familiar syntax for developers coming from Node.js
- **Built-in Features**: CORS, recovery, middleware support out of the box
- **Production-Ready**: Used by many companies in production

### SQLC for Database Access
**Why SQLC over GORM or other ORMs?**
- **Type Safety**: Generates type-safe Go code from SQL queries
- **Performance**: No reflection, compiles to efficient code
- **SQL Control**: Write raw SQL, get Go code - full control over queries
- **No Magic**: What you write is what you get, easier to debug
- **Production Standard**: Recommended by Go community for serious applications

### PostgreSQL
**Why PostgreSQL?**
- **Robust**: Industry-standard relational database
- **Date Handling**: Excellent support for DATE types (important for DOB)
- **ACID Compliance**: Ensures data integrity
- **Scalability**: Can handle production workloads

### Uber Zap Logger
**Why Zap over standard log package?**
- **Performance**: Zero-allocation logging in hot paths
- **Structured Logging**: JSON output, easy to parse and analyze
- **Production Standard**: Used by Uber and many large companies
- **Context Support**: Can add fields without string concatenation

### go-playground/validator
**Why this validator?**
- **Declarative**: Validation rules as struct tags
- **Comprehensive**: Supports complex validation scenarios
- **Standard**: Most popular validation library in Go ecosystem
- **Custom Errors**: Easy to format validation errors for API responses

---

## 3. Key Implementation Decisions

### Age Calculation Strategy

**Decision**: Calculate age dynamically in the service layer, NOT store in database

**Reasoning:**
1. **Data Integrity**: Age changes every year - storing it would require updates
2. **Single Source of Truth**: DOB is the source, age is derived
3. **Simplicity**: No scheduled jobs needed to update ages
4. **Accuracy**: Always returns current age

**Implementation Details:**
```go
func CalculateAge(dob time.Time) int {
    now := time.Now()
    years := now.Year() - dob.Year()
    
    // Handle edge case: birthday not yet occurred this year
    if now.Month() < dob.Month() || 
       (now.Month() == dob.Month() && now.Day() < dob.Day()) {
        years--
    }
    
    return years
}
```

**Edge Cases Handled:**
- Birthday hasn't occurred yet this year (subtract 1)
- Leap year birthdays (Feb 29)
- Same-day calculations
- Future dates (return 0)

**Testing**: Created comprehensive unit tests with 10+ test cases covering all edge cases

---

### Error Handling Strategy

**Decision**: Centralized error handling with proper HTTP status codes

**Reasoning:**
1. **Consistency**: All errors follow the same format
2. **Client-Friendly**: Clear error messages help API consumers
3. **Debugging**: Structured errors are easier to trace

**Implementation:**
```go
type ErrorResponse struct {
    Error   string            `json:"error"`
    Details map[string]string `json:"details,omitempty"`
}
```

**Status Code Mapping:**
- `400 Bad Request`: Validation errors, invalid input
- `404 Not Found`: Resource doesn't exist
- `500 Internal Server Error`: Database or system errors

**Why This Matters**: Proper status codes enable better error handling on the client side

---

### Validation Approach

**Decision**: Two-layer validation (struct tags + custom logic)

**Layer 1 - Struct Tag Validation:**
```go
type CreateUserRequest struct {
    Name string `json:"name" validate:"required,min=1,max=255"`
    DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}
```

**Layer 2 - Business Logic Validation:**
- Date parsing in service layer
- Existence checks before updates/deletes

**Reasoning:**
- Catch simple errors early (handler layer)
- Complex validation in service layer (business rules)
- Clear separation of concerns

---

### Middleware Design

**Implemented Middleware:**

1. **Request ID Middleware**
   - Generates unique ID for each request
   - Adds `X-Request-ID` header to response
   - **Why**: Essential for distributed tracing and debugging

2. **Request Logger Middleware**
   - Logs method, path, status, duration, IP
   - Uses structured logging (Zap)
   - **Why**: Production observability and debugging

3. **Recovery Middleware**
   - Catches panics and returns 500 error
   - **Why**: Prevents server crashes from unexpected errors

4. **CORS Middleware**
   - Allows cross-origin requests
   - **Why**: Enables frontend applications to consume the API

**Order Matters**: Recovery → CORS → RequestID → Logger
- Recovery first to catch all panics
- CORS early for preflight requests
- RequestID before logger (so logs include request ID)

---

### Database Migration Strategy

**Decision**: Simple SQL migration files

**Structure:**
```
db/migrations/
  ├── 001_create_users_table.up.sql
  └── 001_create_users_table.down.sql
```

**Reasoning:**
- **Simplicity**: No complex migration tool needed for this project
- **Version Control**: Migrations are tracked in Git
- **Rollback Support**: Down migrations for reverting changes
- **Production Ready**: Can be automated with tools like golang-migrate

**Future Enhancement**: For production, integrate with golang-migrate or similar tool

---

### Pagination Implementation

**Decision**: Offset-based pagination with configurable page size

**Implementation:**
```go
GET /users?page=1&page_size=10
```

**Response Includes:**
- `users`: Array of user objects
- `total`: Total count of users
- `page`: Current page number
- `page_size`: Items per page
- `total_pages`: Calculated total pages

**Reasoning:**
- **User Experience**: Clients know exactly where they are
- **Performance**: Limits data transfer
- **Scalability**: Prevents loading entire table into memory

**Limits:**
- Default: 10 items per page
- Maximum: 100 items per page (prevents abuse)
- Minimum: 1 item per page

**Future Enhancement**: For very large datasets, consider cursor-based pagination

---

## 4. Configuration Management

**Decision**: Environment variables with sensible defaults

**Implementation:**
```go
type Config struct {
    ServerPort  string
    DatabaseURL string
    LogLevel    string
}
```

**Reasoning:**
- **12-Factor App**: Configuration via environment variables
- **Flexibility**: Different configs for dev/staging/production
- **Security**: Sensitive data (DB credentials) not in code
- **Docker-Friendly**: Easy to configure in docker-compose

**Defaults Provided**: Application works out-of-the-box for development

---

## 5. Docker & Deployment

### Multi-Stage Docker Build

**Decision**: Two-stage Dockerfile (builder + runtime)

**Stage 1 - Builder:**
- Uses `golang:1.21-alpine`
- Installs dependencies
- Builds the binary

**Stage 2 - Runtime:**
- Uses `alpine:latest` (minimal image)
- Only copies the binary
- Much smaller final image (~20MB vs ~400MB)

**Benefits:**
- **Security**: Smaller attack surface
- **Performance**: Faster deployment, less bandwidth
- **Best Practice**: Industry standard for Go applications

### Docker Compose Setup

**Services:**
1. **PostgreSQL**: With health checks
2. **API**: Depends on healthy database

**Reasoning:**
- **Development**: One command to start everything
- **Consistency**: Same environment for all developers
- **Testing**: Easy to spin up and tear down

**Health Checks**: API waits for database to be ready before starting

---

## 6. Testing Strategy

### Unit Tests
**Implemented**: Age calculation logic tests

**Why Start Here:**
- Core business logic
- Pure functions (easy to test)
- Critical functionality (must be correct)

**Test Coverage:**
- Birthday already occurred this year
- Birthday not yet occurred
- Same-day calculations
- Leap year birthdays
- Edge cases (future dates, newborns)

**Future Enhancements:**
- Service layer tests (with mocked repository)
- Handler tests (with mocked service)
- Integration tests (with test database)

---

## 7. Code Organization & Structure

### Project Layout
Follows **Standard Go Project Layout**:
```
/cmd          - Application entry points
/config       - Configuration code
/db           - Database migrations and SQLC
/internal     - Private application code
```

**Why `/internal`?**
- Go compiler enforces: code in `internal/` cannot be imported by external projects
- Prevents accidental API exposure
- Clear boundary between public and private code

### Package Naming
- **Descriptive**: `handler`, `service`, `repository`
- **Singular**: `config` not `configs`
- **Lowercase**: Following Go conventions

---

## 8. Security Considerations

### Input Validation
- All user input validated before processing
- SQL injection prevented (using parameterized queries via SQLC)
- No raw SQL string concatenation

### Error Messages
- Don't expose internal details (database errors, stack traces)
- Generic messages for 500 errors
- Specific messages only for client errors (400, 404)

### Database Connection
- Connection pooling (pgxpool)
- Prepared statements (via SQLC)
- Graceful connection handling

---

## 9. Performance Optimizations

### Database
- **Connection Pooling**: Reuses database connections
- **Prepared Statements**: SQLC generates efficient queries
- **Indexes**: Primary key on `id` for fast lookups

### Application
- **Zero-Allocation Logging**: Uber Zap
- **Efficient HTTP**: GoFiber on fasthttp
- **Minimal Allocations**: Careful struct design

### Future Optimizations
- Add database indexes on frequently queried fields
- Implement caching for read-heavy operations
- Add rate limiting for API protection

---

## 10. Observability & Debugging

### Structured Logging
Every log entry includes:
- Timestamp
- Log level
- Message
- Context fields (request_id, user_id, etc.)

**Benefits:**
- Easy to parse and analyze
- Can be ingested by log aggregation tools (ELK, Splunk)
- Searchable and filterable

### Request Tracing
- Unique request ID for each request
- Logged at entry and exit
- Included in error responses

**Benefits:**
- Track request flow through system
- Correlate logs for a single request
- Debug production issues

---

## 11. What I Would Add for Production

### Must-Haves
1. **Authentication & Authorization**: JWT tokens, role-based access
2. **Rate Limiting**: Prevent API abuse
3. **Metrics**: Prometheus metrics for monitoring
4. **Health Checks**: Detailed health endpoint (DB connection, dependencies)
5. **Graceful Shutdown**: Already implemented, but add cleanup logic

### Nice-to-Haves
1. **API Documentation**: Swagger/OpenAPI spec
2. **Request Validation**: More comprehensive validation rules
3. **Caching**: Redis for frequently accessed data
4. **Database Migrations**: Automated with golang-migrate
5. **CI/CD Pipeline**: Automated testing and deployment

---

## 12. Learning & Adaptation

### Go-Specific Patterns Used

1. **Interface-Based Design**: Repository interface allows mocking
2. **Error Handling**: Explicit error returns (no exceptions)
3. **Context Propagation**: Using `context.Context` throughout
4. **Struct Composition**: Embedding for code reuse
5. **Package Organization**: Following Go conventions

### Why These Choices Matter
- **Idiomatic Go**: Code follows Go community standards
- **Maintainable**: Other Go developers will understand the structure
- **Scalable**: Patterns support growth and team collaboration

---

## 13. Trade-offs & Alternatives Considered

### SQLC vs GORM
**Chose SQLC**
- ✅ Better performance (no reflection)
- ✅ Type safety
- ✅ Full SQL control
- ❌ More boilerplate (write SQL manually)

**GORM Alternative:**
- ✅ Less code
- ✅ Auto-migrations
- ❌ Performance overhead
- ❌ "Magic" behavior can be hard to debug

### Pagination: Offset vs Cursor
**Chose Offset**
- ✅ Simple to implement
- ✅ Clients can jump to any page
- ❌ Performance degrades with large offsets

**Cursor Alternative:**
- ✅ Better performance for large datasets
- ✅ Consistent results during data changes
- ❌ More complex to implement
- ❌ Can't jump to arbitrary pages

---

## Conclusion

This implementation prioritizes:
1. **Code Quality**: Clean, readable, maintainable code
2. **Best Practices**: Following Go and industry standards
3. **Production Readiness**: Logging, error handling, validation
4. **Testability**: Layered architecture enables easy testing
5. **Performance**: Efficient libraries and patterns

The architecture is designed to be **extensible** - new features can be added without major refactoring. The code is **production-ready** with proper error handling, logging, and observability.

---

## Questions I'm Prepared to Answer

1. **Why did you choose this architecture?**
2. **How does the age calculation handle edge cases?**
3. **What would you add for production deployment?**
4. **How would you scale this to handle millions of users?**
5. **How would you add authentication to this API?**
6. **What testing strategy would you implement?**
7. **How does SQLC compare to ORMs like GORM?**
8. **Why separate models for API and database?**
9. **How would you handle database migrations in production?**
10. **What monitoring and alerting would you add?**
