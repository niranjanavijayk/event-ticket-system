// Package model holds the domain types shared by all layers.
package model

import "time"

// Event and booking status values.
const (
	EventScheduled = "SCHEDULED"
	EventCancelled = "CANCELLED"
	EventCompleted = "COMPLETED"

	BookingConfirmed = "CONFIRMED"
	BookingCancelled = "CANCELLED"

	DateLayout = "2006-01-02"
	TimeLayout = "15:04"
)

// Venue is a location that hosts events.
type Venue struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Address     string    `json:"address"`
	MaxCapacity int       `json:"max_capacity"`
	CreatedAt   time.Time `json:"created_at"`
}

// Event is a scheduled happening. Dates and times are strings in the API.
type Event struct {
	ID               int       `json:"id"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	EventDate        string    `json:"event_date"`
	StartTime        string    `json:"start_time"`
	EndTime          string    `json:"end_time"`
	VenueID          int       `json:"venue_id"`
	Venue            *Venue    `json:"venue,omitempty"`
	TotalCapacity    int       `json:"total_capacity"`
	AvailableTickets int       `json:"available_tickets"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Attendee is a registered person.
type Attendee struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	RegisteredAt time.Time `json:"registered_at"`
}

// Booking is a ticket purchase.
type Booking struct {
	ID          int        `json:"id"`
	AttendeeID  int        `json:"attendee_id"`
	EventID     int        `json:"event_id"`
	Quantity    int        `json:"quantity"`
	Status      string     `json:"status"`
	BookedAt    time.Time  `json:"booked_at"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`
	Attendee    *Attendee  `json:"attendee,omitempty"`
	Event       *Event     `json:"event,omitempty"`
}

// EventTickets is a report row: confirmed tickets sold for one event.
type EventTickets struct {
	EventID       int    `json:"event_id"`
	EventName     string `json:"event_name"`
	TotalCapacity int    `json:"total_capacity"`
	TicketsBooked int    `json:"tickets_booked"`
}

// AttendeeTickets is a report row: confirmed tickets held by one attendee.
type AttendeeTickets struct {
	Attendee     Attendee `json:"attendee"`
	TotalTickets int      `json:"total_tickets"`
}
