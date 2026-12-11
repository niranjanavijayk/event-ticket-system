package service

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"event-ticket-system/internal/model"
	"event-ticket-system/internal/repository"
)

// BookingService manages ticket bookings.
type BookingService interface {
	Book(ctx context.Context, in model.BookingInput) (*model.Booking, error)
	Cancel(ctx context.Context, id int) (*model.Booking, error)
	Get(ctx context.Context, id int) (*model.Booking, error)
	List(ctx context.Context, p model.Page) ([]model.Booking, int, error)
	ListByAttendee(ctx context.Context, attendeeID int, p model.Page) ([]model.Booking, int, error)
	ListByEvent(ctx context.Context, eventID int, p model.Page) ([]model.Booking, int, error)
	TopAttendees(ctx context.Context) ([]model.AttendeeTickets, error)
}

type bookingService struct {
	store repository.Store
	clock Clock
}

// NewBookingService builds a BookingService.
func NewBookingService(store repository.Store, clock Clock) BookingService {
	return &bookingService{store, clock}
}

// Book reserves tickets and creates the booking in one transaction.
func (s *bookingService) Book(ctx context.Context, in model.BookingInput) (out *model.Booking, err error) {
	f := fieldErrors{}
	f.positive("attendee_id", in.AttendeeID)
	f.positive("event_id", in.EventID)
	f.positive("quantity", in.Quantity)
	if err := f.err(); err != nil {
		return nil, err
	}
	err = s.store.WithTx(ctx, func(r repository.Repos) error {
		if _, err := r.Attendees.Get(ctx, in.AttendeeID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return model.InvalidReference("attendee_id", fmt.Sprintf("attendee with id %d does not exist", in.AttendeeID))
			}
			return err
		}
		today, now := s.clock.todayAndTime()
		ok, err := r.Events.ReserveTickets(ctx, in.EventID, in.Quantity, today, now)
		if err != nil {
			return err
		}
		if !ok {
			return s.explainRefusal(ctx, r, in)
		}
		out, err = r.Bookings.Create(ctx, in)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// explainRefusal finds out why a reservation matched no row.
func (s *bookingService) explainRefusal(ctx context.Context, r repository.Repos, in model.BookingInput) error {
	e, err := r.Events.Get(ctx, in.EventID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return model.InvalidReference("event_id", fmt.Sprintf("event with id %d does not exist", in.EventID))
	case err != nil:
		return err
	case e.Status != model.EventScheduled:
		return model.Conflict("EVENT_NOT_BOOKABLE", "event is not open for booking")
	case s.clock.started(e.EventDate, e.StartTime):
		return model.Conflict("EVENT_ALREADY_STARTED", "event has already started")
	case e.AvailableTickets == 0:
		return model.Conflict("SOLD_OUT", "no tickets are available for this event")
	default:
		return model.Conflict("INSUFFICIENT_TICKETS", fmt.Sprintf("only %d tickets are available", e.AvailableTickets))
	}
}

// Cancel marks a booking cancelled and returns its tickets to the event.
func (s *bookingService) Cancel(ctx context.Context, id int) (out *model.Booking, err error) {
	err = s.store.WithTx(ctx, func(r repository.Repos) error {
		b, err := r.Bookings.Get(ctx, id)
		if err != nil {
			return notFound(err, "booking", id)
		}
		if b.Status == model.BookingCancelled {
			return model.Conflict("ALREADY_CANCELLED", "booking is already cancelled")
		}
		if b.Event != nil && s.clock.started(b.Event.EventDate, b.Event.StartTime) {
			return model.Conflict("EVENT_ALREADY_STARTED", "bookings cannot be cancelled after the event starts")
		}
		// Lock the event before the booking, the same order event updates use,
		// so the two cannot deadlock.
		if _, err := r.Events.GetForUpdate(ctx, b.EventID); err != nil {
			return err
		}
		// The conditional update makes sure only one request restores tickets.
		ok, err := r.Bookings.Cancel(ctx, id)
		if err != nil {
			return err
		}
		if !ok {
			return model.Conflict("ALREADY_CANCELLED", "booking is already cancelled")
		}
		if err := r.Events.ReleaseTickets(ctx, b.EventID, b.Quantity); err != nil {
			return err
		}
		out, err = r.Bookings.Get(ctx, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *bookingService) Get(ctx context.Context, id int) (*model.Booking, error) {
	b, err := s.store.Repos().Bookings.Get(ctx, id)
	return b, notFound(err, "booking", id)
}

func (s *bookingService) List(ctx context.Context, p model.Page) ([]model.Booking, int, error) {
	return s.store.Repos().Bookings.List(ctx, 0, 0, p)
}

func (s *bookingService) ListByAttendee(ctx context.Context, id int, p model.Page) ([]model.Booking, int, error) {
	r := s.store.Repos()
	if err := exists(ctx, r.Attendees.Get, "attendee", id); err != nil {
		return nil, 0, err
	}
	return r.Bookings.List(ctx, id, 0, p)
}

func (s *bookingService) ListByEvent(ctx context.Context, id int, p model.Page) ([]model.Booking, int, error) {
	r := s.store.Repos()
	if err := exists(ctx, r.Events.Get, "event", id); err != nil {
		return nil, 0, err
	}
	return r.Bookings.List(ctx, 0, id, p)
}

// TopAttendees returns every attendee tied for the most confirmed tickets.
func (s *bookingService) TopAttendees(ctx context.Context) ([]model.AttendeeTickets, error) {
	r := s.store.Repos()
	sums, err := r.Bookings.TicketsByAttendee(ctx)
	if err != nil {
		return nil, err
	}
	best := 0
	for _, n := range sums {
		best = max(best, n)
	}
	ids := []int{}
	for id, n := range sums {
		if n == best {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	out := make([]model.AttendeeTickets, 0, len(ids))
	for _, id := range ids {
		a, err := r.Attendees.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, model.AttendeeTickets{Attendee: *a, TotalTickets: best})
	}
	return out, nil
}
