# Event Management and Ticket Booking System

A REST API for managing venues, events, attendees and ticket bookings, built with **Go, Gin, Ent ORM and PostgreSQL** using a layered architecture. Ticket booking is transactional and prevents overbooking under concurrent requests.

## Contents
- [Features](#features)
- [Tech stack](#tech-stack)
- [Architecture](#architecture)
- [Project structure](#project-structure)
- [Getting started](#getting-started)
- [Configuration](#configuration)
- [Database](#database)
- [API documentation](#api-documentation)
- [Business rules](#business-rules)
- [Error handling](#error-handling)
- [Testing](#testing)
- [Screenshots](#screenshots)
- [Security and performance](#security-and-performance)
- [Design decisions](#design-decisions)
- [Limitations and future work](#limitations-and-future-work)
- [Troubleshooting](#troubleshooting)

## Features
- CRUD for events and venues; register, view and update attendees
- Book and cancel tickets, with the available count updated in the same transaction
- Search events by name; filter by date, status and venue
- Pagination on collection endpoints
- Reports: upcoming, available and full events, tickets per event, top attendees
- Strict request validation with consistent JSON errors

## Tech stack
| Area | Choice |
|---|---|
| Language | Go 1.23+ |
| Web framework | Gin |
| ORM | Ent |
| Database | PostgreSQL 16 |
| Testing | Go `testing`, Postman |

## Architecture
![Layered architecture](docs/architecture.png)

| Layer | Package | Responsibility |
|---|---|---|
| Handler | `internal/handler` | Parse requests, check `binding` tags, choose status codes, write JSON. No business logic. |
| Service | `internal/service` | Business-rule validation, transaction boundaries |
| Repository | `internal/repository` | All database access through Ent |
| Model | `internal/model` | Domain types, inputs and application errors |

Layers talk through interfaces, so services can be unit tested with fake repositories.

## Project structure
```
event-ticket-system/
├── cmd/
│   ├── server/          # API entry point
│   └── migrate/         # database migration command
├── ent/
│   ├── schema/          # Ent entity definitions
│   └── ...              # generated code
├── internal/
│   ├── config/  database/  middleware/  router/
│   ├── handler/  service/  repository/  model/
├── migrations/          # reference SQL schema
├── postman/             # Postman collection
├── docs/                # diagrams, screenshot guide, screenshots
├── setup.sh  setup.bat
```

## Getting started

### Prerequisites
- [Go 1.23 or newer](https://go.dev/dl/)
- PostgreSQL 14 or newer (with pgAdmin or psql)
- Postman

### 1. Install dependencies and generate Ent code
```bash
# Windows
setup.bat
# macOS / Linux
./setup.sh
```
This runs `go generate ./ent`, builds the project and runs the unit tests.

### 2. Create the database
In pgAdmin or psql:
```sql
CREATE DATABASE event_booking;
```
Then set your PostgreSQL password:
```powershell
# Windows PowerShell
$env:DATABASE_URL="postgres://postgres:YOUR_PASSWORD@localhost:5432/event_booking?sslmode=disable"
```
```bash
# macOS / Linux
export DATABASE_URL="postgres://postgres:YOUR_PASSWORD@localhost:5432/event_booking?sslmode=disable"
```

### 3. Run the API
```bash
go run ./cmd/server
```
Tables are created automatically on start. The API listens on `http://localhost:8080`.

```bash
curl http://localhost:8080/health   # {"status":"ok"}
curl http://localhost:8080/ready    # {"status":"ready"}
```

## Configuration
Set these environment variables to override the defaults.

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP port |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/event_booking?sslmode=disable` | PostgreSQL connection |
| `APP_TIMEZONE` | `Asia/Kolkata` | Time zone for event dates and times |
| `AUTO_MIGRATE` | `true` | Apply the schema on start |
| `RATE_LIMIT_PER_MINUTE` | `300` | Requests per client IP; `0` disables |
| `API_KEY` | empty | If set, write requests need `Authorization: Bearer <API_KEY>` |
| `GIN_MODE` | `debug` | Use `release` in production |

## Database

### ER diagram
![ER diagram](docs/er-diagram.png)

### Relationships
- One venue hosts many events
- One event has many bookings
- One attendee makes many bookings

### Constraints and indexes
| Table | Constraints | Indexes |
|---|---|---|
| venues | `max_capacity > 0` | primary key |
| events | FK to venue (restrict), `total_capacity > 0`, `0 <= available_tickets <= total_capacity`, `end_time > start_time`, valid status | `(event_date, status)`, `venue_id` |
| attendees | unique email | `email` |
| bookings | FKs to event and attendee (restrict), `quantity > 0`, valid status | `attendee_id`, `(event_id, status)` |

### Migrations
Migrations are implemented with Ent's schema migration.
```bash
go run ./cmd/migrate          # apply
go run ./cmd/migrate -print   # preview the SQL
```
`migrations/001_init.sql` is a readable reference of the same design. Use either it or Ent migration on an empty database, not both.

## API documentation
Base URL: `http://localhost:8080/api/v1`. Bodies are JSON and need `Content-Type: application/json`. Timestamps are ISO 8601 in UTC; `event_date`, `start_time` and `end_time` are local to `APP_TIMEZONE`.

### Venues
| Method | Path | Description | Success |
|---|---|---|---|
| POST | `/venues` | Create a venue | 201 |
| GET | `/venues` | List (`search`, `page`, `page_size`) | 200 |
| GET | `/venues/{id}` | View a venue | 200 |
| PUT | `/venues/{id}` | Update a venue | 200 |
| DELETE | `/venues/{id}` | Delete a venue without events | 204 |

### Events
| Method | Path | Description | Success |
|---|---|---|---|
| POST | `/events` | Create an event | 201 |
| GET | `/events` | List (`search`, `date`, `status`, `venue_id`) | 200 |
| GET | `/events/upcoming` | Scheduled events not yet started | 200 |
| GET | `/events/available` | Upcoming events with tickets left | 200 |
| GET | `/events/full` | Events at full capacity | 200 |
| GET | `/events/{id}` | Details with venue | 200 |
| PUT | `/events/{id}` | Update an event | 200 |
| DELETE | `/events/{id}` | Delete an event without active bookings | 204 |
| GET | `/events/{id}/bookings` | Bookings for an event | 200 |

### Attendees
| Method | Path | Description | Success |
|---|---|---|---|
| POST | `/attendees` | Register | 201 |
| GET | `/attendees` | List (`search` on name or email) | 200 |
| GET | `/attendees/{id}` | View | 200 |
| PUT | `/attendees/{id}` | Update | 200 |
| GET | `/attendees/{id}/bookings` | Bookings by attendee | 200 |

### Bookings and reports
| Method | Path | Description | Success |
|---|---|---|---|
| POST | `/bookings` | Book tickets | 201 |
| GET | `/bookings` | List all bookings | 200 |
| GET | `/bookings/{id}` | Booking details | 200 |
| PATCH | `/bookings/{id}/cancel` | Cancel and restore tickets | 200 |
| GET | `/reports/tickets-per-event` | Confirmed tickets per event | 200 |
| GET | `/reports/top-attendees` | Attendee(s) with the most tickets | 200 |

### Pagination
`?page=1&limit=10` (default 10, maximum 100).
```json
{ "data": [], "pagination": { "page": 1, "limit": 10, "total": 0, "total_pages": 0 } }
```

### Request examples

**Venue**
```json
{ "name": "Grand Hall", "address": "12 MG Road, Bengaluru", "max_capacity": 500 }
```

**Event** (`status` is optional; on update it may be `CANCELLED` or `COMPLETED`)
```json
{
  "name": "Tech Summit",
  "description": "Annual developer conference",
  "event_date": "2030-03-15",
  "start_time": "10:00",
  "end_time": "17:00",
  "venue_id": 1,
  "total_capacity": 100
}
```

**Attendee**
```json
{ "name": "Asha Rao", "email": "asha@example.com", "phone": "+919876543210" }
```

**Booking**
```json
{ "attendee_id": 1, "event_id": 1, "quantity": 2 }
```

**Example booking response** (`201 Created`, nested objects shortened)
```json
{
  "data": {
    "id": 1, "attendee_id": 1, "event_id": 1, "quantity": 2,
    "status": "CONFIRMED", "booked_at": "2026-12-11T07:30:00Z",
    "attendee": { "id": 1, "name": "Asha Rao" },
    "event": { "id": 1, "name": "Tech Summit", "available_tickets": 98 }
  }
}
```

## Business rules
- A new event must start in the future, and `end_time` must be after `start_time` (same day).
- Event capacity cannot exceed venue capacity, or drop below tickets already sold.
- Venue capacity cannot drop below the capacity of any of its events.
- Booking is allowed only for `SCHEDULED` events that have not started and have enough tickets.
- A booking can be cancelled once, and only before the event starts.
- Cancelling an event cancels its bookings. `CANCELLED` and `COMPLETED` events are read only.
- An event with confirmed bookings cannot be deleted. Deleting an event removes its cancelled bookings.
- Emails are unique, ignoring case.

### How overbooking is prevented
Booking runs in one transaction. Tickets are reserved with a single conditional update:
```sql
UPDATE events SET available_tickets = available_tickets - $qty
WHERE id = $id AND status = 'SCHEDULED' AND available_tickets >= $qty
  AND /* event has not started */;
```
PostgreSQL locks the row, so a second request waits and then re-checks the condition. If no row is updated, the booking is refused. If creating the booking fails, the whole transaction rolls back. A database `CHECK` constraint is the final safeguard.

## Error handling
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "request validation failed",
    "fields": { "email": "is not a valid email address" }
  }
}
```
| Status | Meaning | Example codes |
|---|---|---|
| 400 | Invalid input | `VALIDATION_ERROR`, `INVALID_JSON`, `EMPTY_BODY`, `INVALID_TYPE` |
| 401 | Missing or wrong API key | `UNAUTHORIZED` |
| 404 | Resource not found | `NOT_FOUND`, `ROUTE_NOT_FOUND` |
| 405 | Method not allowed | `METHOD_NOT_ALLOWED` |
| 409 | Conflicts with current state | `SOLD_OUT`, `INSUFFICIENT_TICKETS`, `DUPLICATE_EMAIL`, `ALREADY_CANCELLED` |
| 413 / 415 | Body too large / not JSON | `BODY_TOO_LARGE`, `UNSUPPORTED_MEDIA_TYPE` |
| 422 | Referenced record does not exist | `INVALID_REFERENCE` |
| 429 | Rate limit exceeded | `RATE_LIMITED` |
| 500 | Unexpected error (details only in logs) | `INTERNAL_ERROR` |

## Testing
```bash
go test -v ./...                        # unit tests for business rules
```
**Postman:** import `postman/EventTicketBooking.postman_collection.json` and run the collection in order. Each request asserts its expected status code.

See the [screenshot guide](docs/SCREENSHOTS.md) for how each screenshot below is captured.

## Screenshots

### Successful requests

**Create event** (201)

![Create event](docs/screenshots/01-create-event.png)

**Register attendee** (201)

![Register attendee](docs/screenshots/02-register-attendee.png)

**Book tickets** (201)

![Book tickets](docs/screenshots/03-book-tickets.png)

**Cancel booking** (200)

![Cancel booking](docs/screenshots/04-cancel-booking.png)

### Failed requests

**Invalid email** (400)

![Invalid email](docs/screenshots/05-invalid-email.png)

**Duplicate email** (409)

![Duplicate email](docs/screenshots/06-duplicate-email.png)

**Sold out** (409)

![Sold out](docs/screenshots/07-sold-out.png)

**Malformed JSON** (400)

![Malformed JSON](docs/screenshots/08-malformed-json.png)

## Security and performance
**Security**
- Parameterised queries through Ent
- Strict JSON decoding: unknown fields rejected, body limited to 1 MB
- Per-IP rate limiting and optional API key for write requests
- Security headers; proxy headers not trusted
- Internal errors are logged, never returned to clients
- HTTP server timeouts

**Performance and operations**
- Indexes on common filter and foreign key columns
- Connection pool limits
- Eager loading to avoid N+1 queries in listings
- Pagination with a maximum page size
- Structured logs with request IDs; `/health` and `/ready` endpoints

## Design decisions
| Decision | Why | Trade-off |
|---|---|---|
| Conditional update for booking | Short lock, no read-then-write race | A second query is needed to explain a refusal |
| Row locks (`FOR UPDATE`) for venue and event changes | Capacity rules stay true under concurrency; fixed order (venue, then event) | Updates to one venue run one at a time |
| Repository interfaces with a `Store.WithTx` | Services control transactions without depending on Ent | Extra mapping between Ent and domain types |
| `422` for bad references, `404` for bad URLs | Clients can tell the two apart | One more status code to handle |
| Bookings are cancelled, not deleted | Keeps history | Queries must filter by status |

## Implementation explanation
See [docs/IMPLEMENTATION_EXPLANATION.md](docs/IMPLEMENTATION_EXPLANATION.md) for how the code works.

## Limitations and future work
- No user accounts or roles; the API key is a basic safeguard and read endpoints (including attendee details) are public
- Rate limit counters are in memory, so they apply per instance
- Name search uses `ILIKE`; a trigram index would help with large data
- Top-attendee report aggregates all confirmed bookings in memory
- Next steps: JWT authentication, integration tests in CI, versioned migrations, OpenAPI docs

## Troubleshooting
| Problem | Fix |
|---|---|
| `package event-ticket-system/ent/... is not in std` or missing package | Run the setup script to generate Ent code |
| `ping database: connection refused` | Start the PostgreSQL service |
| `password authentication failed` | Set `DATABASE_URL` with your own PostgreSQL password |
| `database "event_booking" does not exist` | Create it (step 2) |
| Port 8080 already in use | Set `PORT` to another value and update the Postman variables |
