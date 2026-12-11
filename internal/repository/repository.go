// Package repository contains all database access.
package repository

import (
	"context"
	"errors"

	"event-ticket-system/internal/model"
)

// Errors returned by repositories, independent of the ORM.
var (
	ErrNotFound  = errors.New("record not found")
	ErrDuplicate = errors.New("duplicate record")
)

// VenueRepository stores venues.
type VenueRepository interface {
	Create(ctx context.Context, in model.VenueInput) (*model.Venue, error)
	Get(ctx context.Context, id int) (*model.Venue, error)
	// GetForUpdate locks the row until the transaction ends.
	GetForUpdate(ctx context.Context, id int) (*model.Venue, error)
	List(ctx context.Context, p model.Page, search string) ([]model.Venue, int, error)
	Update(ctx context.Context, id int, in model.VenueInput) (*model.Venue, error)
	Delete(ctx context.Context, id int) error
}

// EventRepository stores events.
type EventRepository interface {
	Create(ctx context.Context, e model.Event) (*model.Event, error)
	Get(ctx context.Context, id int) (*model.Event, error)
	GetForUpdate(ctx context.Context, id int) (*model.Event, error)
	List(ctx context.Context, f model.EventFilter, p model.Page) ([]model.Event, int, error)
	Update(ctx context.Context, e model.Event) (*model.Event, error)
	Delete(ctx context.Context, id int) error
	CountByVenue(ctx context.Context, venueID int) (int, error)
	MaxCapacityByVenue(ctx context.Context, venueID int) (int, error)
	// ReserveTickets atomically subtracts qty if the event is bookable and has
	// enough tickets. It returns false when no row matched.
	ReserveTickets(ctx context.Context, id, qty int, today, nowTime string) (bool, error)
	ReleaseTickets(ctx context.Context, id, qty int) error
}

// AttendeeRepository stores attendees.
type AttendeeRepository interface {
	Create(ctx context.Context, in model.AttendeeInput) (*model.Attendee, error)
	Get(ctx context.Context, id int) (*model.Attendee, error)
	List(ctx context.Context, p model.Page, search string) ([]model.Attendee, int, error)
	Update(ctx context.Context, id int, in model.AttendeeInput) (*model.Attendee, error)
}

// BookingRepository stores bookings.
type BookingRepository interface {
	Create(ctx context.Context, in model.BookingInput) (*model.Booking, error)
	Get(ctx context.Context, id int) (*model.Booking, error)
	// List filters by attendee and/or event; zero means "any".
	List(ctx context.Context, attendeeID, eventID int, p model.Page) ([]model.Booking, int, error)
	// Cancel flips CONFIRMED to CANCELLED. It returns false if already cancelled.
	Cancel(ctx context.Context, id int) (bool, error)
	CountConfirmedByEvent(ctx context.Context, eventID int) (int, error)
	CancelAllByEvent(ctx context.Context, eventID int) error
	DeleteByEvent(ctx context.Context, eventID int) error
	TicketsByEvents(ctx context.Context, eventIDs []int) (map[int]int, error)
	TicketsByAttendee(ctx context.Context) (map[int]int, error)
}

// Repos groups the repositories that share one connection or transaction.
type Repos struct {
	Venues    VenueRepository
	Events    EventRepository
	Attendees AttendeeRepository
	Bookings  BookingRepository
}

// Store gives access to repositories and transactions.
type Store interface {
	Repos() Repos
	// WithTx commits if fn returns nil and rolls back otherwise.
	WithTx(ctx context.Context, fn func(Repos) error) error
}
