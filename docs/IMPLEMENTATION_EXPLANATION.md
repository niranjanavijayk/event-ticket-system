# Implementation explanation

## 1. What the project does
A REST API where organisers create venues and events, people register as attendees, and attendees book or cancel tickets.

## 2. How one request flows
Example: `POST /api/v1/bookings`

1. **Router** (`internal/router`) runs middleware (logging, security, rate limit) and picks the handler.
2. **Handler** (`internal/handler/booking.go`) reads the JSON, checks the `binding:"required"` tags and calls the service.
3. **Service** (`internal/service/booking.go`) applies the rules inside a transaction.
4. **Repository** (`internal/repository`) runs the Ent queries on PostgreSQL.
5. **Handler** returns `201` with the booking, or `writeError()` turns the error into a status code.

## 3. Layers
| Layer | Does | Does not |
|---|---|---|
| Handler | HTTP and JSON | Business rules |
| Service | Business rules, transactions | Use `gin.Context` |
| Repository | Database queries | Decide business outcomes |
| Model | Shared structs and errors | Depend on other layers |

Each layer calls the next through an **interface**, so tests can swap the database for a fake.

## 4. Booking logic
1. Check that quantity is positive and the attendee exists.
2. Subtract tickets with one conditional update: it only succeeds if the event is scheduled, has not started and has enough tickets.
3. Create the booking.
4. Commit. Any error rolls back both changes.

**Why not read the count first and then update?** Two requests could both read "1 ticket left" and both book it. Putting the check inside the `UPDATE` makes PostgreSQL lock the row, so the second request re-checks after the first finishes.

**Cancellation** changes the status from `CONFIRMED` to `CANCELLED` only once, then adds the tickets back in the same transaction.

## 5. Database
Four tables: `venues`, `events`, `attendees`, `bookings`.
- One venue has many events; one event has many bookings; one attendee has many bookings.
- Foreign keys sit on the "many" side.
- `CHECK` constraints stop negative or excess ticket counts.
- Indexes cover the columns used for filtering and joining.

## 6. Ent ORM
- Schemas are written in `ent/schema`; `go generate ./ent` creates the client code.
- **Edges** define relationships.
- **Predicates** such as `event.NameContainsFold` build filters.
- **Eager loading** (`WithVenue`, `WithAttendee`) avoids a query inside a loop.
- `client.Schema.Create` performs the migration.

## 7. Validation and errors
| Check | Where | Status |
|---|---|---|
| Malformed JSON, wrong type, missing field | Handler | 400 |
| Email format, dates, capacity | Service | 400 |
| Record in the URL not found | Service | 404 |
| Sold out, duplicate email, already cancelled | Service | 409 |
| Venue, attendee or event in the body not found | Service | 422 |

## 8. Questions you may be asked
**Why Ent?** Type-safe queries generated from Go schemas.

**What is a transaction?** A group of operations that all succeed or all fail.

**Why both service validation and database constraints?** The service gives clear messages; the database is the last safeguard.

**PUT or PATCH?** `PUT` replaces a resource; `PATCH` is used to cancel a booking because only its status changes.
