# Mini Airbnb - Backend

A Go REST API for a short-term rental platform. Hosts will be able to list houses, and guests will be able to book and pay for stays. The API currently supports registration, login, user profiles, and admin role management. PostgreSQL already has tables for houses, bookings, and payments. Their API endpoints are planned.

## Tech stack

| Tool | Role in the project |
| --- | --- |
| Go and Gin | HTTP server, routing, request validation, and middleware |
| PostgreSQL and `pgxpool` | Persistent storage, pooled database connections, and parameterized SQL |
| bcrypt | Password hashing and verification |
| `golang-jwt/jwt/v5` | Signing and verifying JSON Web Tokens |
| `godotenv` | Loading local environment variables |

## Run locally

1. Install the Go version declared in [`go.mod`](go.mod) and create a PostgreSQL database. The database user needs permission to create tables on first startup.
2. Copy the environment template and fill in the values.

   ```sh
   cp .env.example .env
   ```

   | Variable | Value |
   | --- | --- |
   | `DATABASE_URL` | Connection URL for your PostgreSQL database, with the SSL settings your provider requires |
   | `JWT_SECRET` | A private, randomly generated signing secret |

   Keep `.env` out of version control.

3. Run the API from the project directory.

   ```sh
   go run .
   ```

   The server listens on `http://localhost:8080`. On startup, it checks the database connection and creates any missing tables.

## API endpoints

| Method | Path | Access | What it does |
| --- | --- | --- | --- |
| `POST` | `/auth/register` | Public | Creates an account and returns its profile with `201 Created`. |
| `POST` | `/auth/login` | Public | Checks credentials and returns a `token` and a `user` object. |
| `GET` | `/me` | Signed-in user | Returns the profile for the user ID in the verified token. |
| `GET` | `/users` | Admin | Lists user profiles. |
| `PATCH` | `/users/:id/role` | Admin | Sets the target user's role to `user` or `admin` and returns the updated profile. |

### Try the API

1. In Postman, send `POST http://localhost:8080/auth/register` with a JSON body like this.

   ```json
   {"name":"Demo User","email":"demo@example.com","password":"local-demo-password"}
   ```

2. Send `POST http://localhost:8080/auth/login` with the same email and password. Copy the `token` from the response.
3. Send `GET http://localhost:8080/me`. In the Authorization tab, select **Bearer Token** and paste the token. A valid token for an existing user returns `200 OK`. A missing, invalid, or expired token returns `401 Unauthorized`.
4. With an admin token, send `PATCH http://localhost:8080/users/2/role` with `{"role":"admin"}`, using the ID of an existing test account. A signed-in caller without the admin role receives `403 Forbidden`.

New registrations default to `user`. If the database has no admin yet, use your database administration tools to set the first trusted account's `users.role` to `admin`.

## How requests flow

1. Registration stores a bcrypt password hash. User profiles returned by the API omit that hash.
2. Login verifies the password and issues an HS256 JWT with the user ID, role, and a 24-hour expiration.
3. Protected requests send `Authorization: Bearer <token>`. The authentication middleware verifies the signature and expiration, validates the claims, and puts the user ID into Gin's request context.
4. Admin routes use that ID to read the caller's **current role** from PostgreSQL. A role change applies to subsequent requests even if the user still has a valid token issued before the change.
5. The route handler runs after the middleware checks pass and returns JSON.

## Project layout

| File | Responsibility |
| --- | --- |
| [`main.go`](main.go) | Starts the server and registers routes. |
| [`db.go`](db.go) | Loads environment variables and opens the PostgreSQL connection pool. |
| [`schema.go`](schema.go) | Creates the tables and their foreign key constraints. |
| [`models.go`](models.go) | Defines the user model and registration and login inputs. |
| [`auth.go`](auth.go) | Registers users, verifies credentials, and signs tokens. |
| [`middleware.go`](middleware.go) | Verifies bearer tokens and checks role-based permissions. |
| [`users.go`](users.go) | Lists users, fetches the signed-in user's profile, and updates roles. |

## Database relationships

| Table | Purpose and relationships |
| --- | --- |
| `users` | Stores accounts with a unique email, password hash, and role. A user can own multiple houses and make multiple bookings. |
| `houses` | Stores listings with an owner, name, occupant capacity, and price per night. A house can have multiple bookings. |
| `bookings` | Links a guest to a house and stores the number of nights and booking status. |
| `payments` | Stores payment amount, provider, status, and an external reference. A unique booking ID allows at most one payment row per booking in the current schema. |

## Roadmap

- [ ] **Redis login rate limiting** — Track repeated login attempts over a time window and return `429 Too Many Requests` when the limit is reached.
- [ ] **House listings** — Add PostgreSQL-backed create, read, update, and delete endpoints with ownership checks.
- [ ] **Bookings** — Add endpoints for guests to create and view bookings, plus rules for booking status changes.
- [ ] **Automated tests** — Use Go's `testing` and `net/http/httptest` packages to cover login, JWT verification, role checks, and the rental endpoints as they are added.
- [ ] **External API integration** — Use Go's HTTP client to call an external service and handle its responses and errors.
- [ ] **Payment gateway** — Create checkout sessions, verify payment webhooks, and update payment and booking status.

## Development checks

```sh
go test ./...
go vet ./...
```

The repository does not have automated tests yet. Use the endpoint examples above for manual verification.
