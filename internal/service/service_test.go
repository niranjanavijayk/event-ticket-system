package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"event-ticket-system/internal/model"
	"event-ticket-system/internal/repository"
)

// The fakes embed the interfaces and override only what each test needs.
type fakeStore struct{ repos repository.Repos }

func (f fakeStore) Repos() repository.Repos { return f.repos }
func (f fakeStore) WithTx(_ context.Context, fn func(repository.Repos) error) error {
	return fn(f.repos)
}

type fakeAttendees struct{ repository.AttendeeRepository }

func (fakeAttendees) Get(_ context.Context, id int) (*model.Attendee, error) {
	if id != 1 {
		return nil, repository.ErrNotFound
	}
	return &model.Attendee{ID: 1}, nil
}
func (fakeAttendees) Create(context.Context, model.AttendeeInput) (*model.Attendee, error) {
	return nil, repository.ErrDuplicate
}

type fakeEvents struct {
	repository.EventRepository
	available int
}

func (f *fakeEvents) ReserveTickets(_ context.Context, _, qty int, _, _ string) (bool, error) {
	if qty > f.available {
		return false, nil
	}
	f.available -= qty
	return true, nil
}
func (f *fakeEvents) Get(context.Context, int) (*model.Event, error) {
	return &model.Event{Status: model.EventScheduled, EventDate: "2030-01-01", StartTime: "10:00", AvailableTickets: f.available}, nil
}

type fakeBookings struct{ repository.BookingRepository }

func (fakeBookings) Create(_ context.Context, in model.BookingInput) (*model.Booking, error) {
	return &model.Booking{ID: 1, Quantity: in.Quantity, Status: model.BookingConfirmed}, nil
}

func clock() time.Time { return time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC) }

func store(available int) fakeStore {
	return fakeStore{repository.Repos{
		Attendees: fakeAttendees{}, Events: &fakeEvents{available: available}, Bookings: fakeBookings{},
	}}
}

func code(err error) string {
	var e *model.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func TestBook(t *testing.T) {
	cases := []struct {
		name      string
		available int
		in        model.BookingInput
		want      string
	}{
		{"success", 5, model.BookingInput{AttendeeID: 1, EventID: 1, Quantity: 2}, ""},
		{"negative quantity", 5, model.BookingInput{AttendeeID: 1, EventID: 1, Quantity: -1}, "VALIDATION_ERROR"},
		{"unknown attendee", 5, model.BookingInput{AttendeeID: 9, EventID: 1, Quantity: 1}, "INVALID_REFERENCE"},
		{"sold out", 0, model.BookingInput{AttendeeID: 1, EventID: 1, Quantity: 1}, "SOLD_OUT"},
		{"too many", 2, model.BookingInput{AttendeeID: 1, EventID: 1, Quantity: 3}, "INSUFFICIENT_TICKETS"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewBookingService(store(tc.available), clock).Book(context.Background(), tc.in)
			if got := code(err); got != tc.want || (tc.want == "" && err != nil) {
				t.Fatalf("got code %q (err %v), want %q", got, err, tc.want)
			}
		})
	}
}

func TestRegisterAttendee(t *testing.T) {
	s := NewAttendeeService(store(0))
	_, err := s.Register(context.Background(), model.AttendeeInput{Name: "A", Email: "bad", Phone: "9876543210"})
	if code(err) != "VALIDATION_ERROR" {
		t.Fatalf("invalid email: got %v", err)
	}
	_, err = s.Register(context.Background(), model.AttendeeInput{Name: "A", Email: "a@example.com", Phone: "9876543210"})
	if code(err) != "DUPLICATE_EMAIL" {
		t.Fatalf("duplicate email: got %v", err)
	}
}

func TestEventValidation(t *testing.T) {
	_, err := NewEventService(store(0), clock).Create(context.Background(), model.EventInput{
		Name: "Past", EventDate: "2020-01-01", StartTime: "10:00", EndTime: "09:00", VenueID: 1, TotalCapacity: 10,
	})
	var e *model.Error
	if !errors.As(err, &e) || e.Fields["event_date"] == "" || e.Fields["end_time"] == "" {
		t.Fatalf("expected date and time errors, got %v", err)
	}
}
