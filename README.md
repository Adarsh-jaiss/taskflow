# TaskFlow API

## 1. Overview

TaskFlow is a task management backend API that supports:
- user registration and login with JWT authentication
- project CRUD operations
- task CRUD operations inside projects
- project-level task statistics (by status and assignee)

Tech stack used:
- Go + Gin
- PostgreSQL
- JWT + bcrypt
- SQL migrations (`golang-migrate`)
- Swagger/OpenAPI docs
- Docker and Docker Compose

---

## 2. Architecture Decisions

This project follows a layered structure:
- `routes` wires HTTP routes and middleware
- `controllers` handle HTTP concerns and request validation
- `service` (interactors) contains business logic
- `repository` performs DB queries
- `internal/database/migrations` keeps schema and seed SQL versioned

### Why this structure

* **Clear separation of concerns**: Controllers handle HTTP, the service layer contains business logic, and repositories manage database interactions. This keeps each layer focused and easier to reason about.

* **Testability**: Business logic is isolated in the service layer, making it easy to unit test without depending on HTTP or database layers.

* **Maintainability**: Changes in one layer (e.g., database schema or API contract) have minimal impact on others due to well-defined boundaries.

* **Explicit data access**: SQL queries are kept close to repository methods, making them transparent, debuggable, and easy to optimize when needed.

* **Abstraction via interfaces**: Interfaces are used for repositories and interactors, enabling loose coupling and easier mocking during tests.

* **Scalability of codebase**: This structure supports adding new features without creating tightly coupled or monolithic code.

* **Structured error handling**:

  * Errors are created in the service layer using a unified error type (`HTTPError`) with status codes and messages.
  * Controllers translate these into consistent JSON responses.
  * Database errors (e.g., `sql.ErrNoRows`) are mapped to proper HTTP semantics (404, 401, etc.).
  * This ensures predictable, debuggable, and user-friendly API behavior.

* **Single responsibility principle (SRP)**: Each component has one well-defined responsibility, reducing complexity and improving readability.

* **Dependency inversion principle (DIP)**: Higher-level modules (services) depend on abstractions (interfaces), not concrete implementations.

* **Predictable data flow**: Request → Controller → Service → Repository → DB → Response ensures a consistent and traceable execution path.

## 3. Key Design Tradeoffs

### 1. SQL vs. ORM
- **Chosen:** Raw SQL
- **Reason:** Provides direct control, transparency, and better performance for complicated queries like joins and aggregations.
- **Tradeoff:** Slightly more verbose code compared to using an ORM.

### 2. Authorization Location
- **Chosen:** Service-layer authorization (application-level, not in the DB).
- **Reason:** Centralizes business logic, making it clearer and easier to extend or test.
- **Tradeoff:** May require multiple queries to validate permissions, as opposed to a single atomic SQL statement.

### 3. Pagination Strategy
- **Chosen:** LIMIT/OFFSET with an "has_more" flag.
- **Reason:** Simple and straightforward for our current scale.
- **Tradeoff:** This approach becomes inefficient on very large datasets; cursor-based pagination may be added in the future.

### 4. Database Migrations (No ORM auto-migrations)
- **Chosen:** Explicit versioned migrations using `golang-migrate`.
- **Reason:** Keeps schema changes deterministic, reviewable, and repeatable.
- **Tradeoff:** Requires migrations and schema changes to be manually written in SQL.

## 3. Running Locally 

Clone the repository and navigate to the project directory:

```bash
```bash
git clone https://github.com/adarsh-jaiss/taskflow
cd taskflow
```

1. **Using Docker**

Assumptions:
- Docker is installed
- No local Go/Postgres/migrate binaries are required

```bash
docker-compose up
```

2. **Without Docker**
- Ensure Go, make, postgres and `golang-migrate` are installed

- Update .env with your postgres DB credentials
```bash
cp .env.example .env
```
- run db migrations
  
```bash
make migrate-postgres-up
```

- Start the server

```bash
make run
```
## 4. API Documentation

Swagger documentation is available at `http://localhost:8080/v1/docs/index.html` after starting the server. It includes details on all endpoints, request/response schemas, and authentication requirements.

Or if you to use postman, you can import the `postman/taskflow.postman_collection.json` file into your postman collection.

## 5. Integration tests

Only these 3 integration test cases are currently covered:
- `TestAuthRegisterAndLogin`
  - covers `POST /v1/auth/register` and `POST /v1/auth/login`
- `TestAuthLoginUnauthorizedForWrongPassword`
  - covers invalid login response for `POST /v1/auth/login`
- `TestTasksCreateAndListForProject`
  - covers `POST /v1/projects/:id/tasks` and verification via `GET /v1/projects/:id/tasks`

Test files:
- `tests/integration/auth_routes_test.go`
- `tests/integration/tasks_routes_test.go`
- `tests/integration/test_helpers.go`

Prerequisites:
- Postgres must be running and reachable using env values from `.env`

Run tests:
```bash
# start the project (or postgres)
docker-compose up -d 

# run integration tests without cache
go test -count=1 ./tests/integration -v
```

### View production logs

Application logs are written using `LOG_DIR`.
- If `LOG_DIR` is not set, default is `./logs` and the file is `./logs/app.log`.
- If `LOG_DIR` is set, logs are written to `${LOG_DIR}/app.log`.

```bash
# Tail app logs (default path)
tail -f logs/app.log

# Read last 200 lines (default path)
tail -n 200 logs/app.log

# Search for errors (default path)
grep "ERROR" logs/app.log

# If you use custom LOG_DIR
export LOG_DIR=./my-logs
tail -f "$LOG_DIR/app.log"

# Container commands (works for both default/custom LOG_DIR)
docker exec -it api-server sh -c 'tail -f "${LOG_DIR:-./logs}/app.log"'
docker exec -it api-server sh -c 'tail -n 200 "${LOG_DIR:-./logs}/app.log"'
docker exec -it api-server sh -c 'grep "ERROR" "${LOG_DIR:-./logs}/app.log"'

# Increase runtime log verbosity if needed by changing the log level to debug
curl -X POST http://localhost:8080/v1/admin/log-level \
  -H "Content-Type: application/json" \
  -d '{"level":"debug"}'
```

## 6. What I'd Do With More Time

If I had more time, I would focus on:

1. **Authentication**
- Introducing a refresh token flow with rotating tokens to improve session security and reduce the risk of token leakage.
- Adding token revocation and logout support, allowing users to explicitly invalidate sessions (important for multi-device login scenarios).

2. **Notifications**
- Implementing email reminders for tasks with upcoming due dates to improve user engagement and task tracking.
- Introducing a background worker system (e.g., cron jobs or queue-based workers) to handle asynchronous jobs like sending emails.

3. **Performance**
- Adding Redis-based caching for frequently accessed list APIs, such as:
  - `/projects`
  - `/tasks`
- Implementing cache invalidation strategies on write operations (create/update/delete) to ensure data consistency.

4. **Scalability**
- Replacing offset-based pagination with cursor-based pagination for better performance on large datasets.
- Optimizing database queries and indexing strategies to handle high data volume and concurrent access efficiently.

5. **Testing**
- Adding integration tests covering:
  - Authentication flows (login, token validation)
  - Authorization rules (project ownership, task permissions)
  - Complete task lifecycle (create → update → delete)

