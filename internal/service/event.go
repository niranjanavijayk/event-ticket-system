package service

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"event-ticket-system/internal/model"
	"event-ticket-system/internal/repository"
)

// EventService manages events.
type EventService interface {
	Create(ctx context.Context, in model.EventInput) (*model.Event, error)
	Get(ctx context.Context, id int) (*model.Event, error)
	List(ctx context.Context, f model.EventFilter, p model.Page) ([]model.Event, int, error)
	Update(ctx context.Context, id int, in model.EventInput) (*model.Event, error)
	Delete(ctx context.Context, id int) error
	TicketReport(ctx context.Context, p model.Page) ([]model.EventTickets, int, error)
}

type eventService struct {
	store repository.Store
	clock Clock
}

// NewEventService builds an EventService.
func NewEventService(store repository.Store, clock Clock) EventService {
	return &eventService{store, clock}
}

func validStatus(s string) bool {
	return s == model.EventScheduled || s == model.EventCancelled || s == model.EventCompleted
}

func validateEvent(in *model.EventInput) fieldErrors {
	trim(&in.Name, &in.Description, &in.EventDate, &in.StartTime, &in.EndTime, &in.Status)
	f := fieldErrors{}
	f.text("name", in.Name, 200)
	if utf8.RuneCountInString(in.Description) > 2000 {
		f["description"] = "is too long"
	}
	if _, err := time.Parse(model.DateLayout, in.EventDate); err != nil {
		f["event_date"] = "is required in YYYY-MM-DD format and must be a real date"
	}
	start, startErr := time.Parse(model.TimeLayout, in.StartTime)
	if startErr != nil || len(in.StartTime) != 5 {
		f["start_time"] = "is required in HH:MM (24-hour) format"
	}
	end, endErr := time.Parse(model.TimeLayout, in.EndTime)
	if endErr != nil || len(in.EndTime) != 5 {
		f["end_time"] = "is required in HH:MM (24-hour) format"
	} else if startErr == nil && !end.After(start) {
		f["end_time"] = "must be after start_time"
	}
	f.positive("venue_id", in.VenueID)
	f.positive("total_capacity", in.TotalCapacity)
	if in.Status != "" && !validStatus(in.Status) {
		f["status"] = "must be SCHEDULED, CANCELLED or COMPLETED"
	}
	return f
}

// checkVenue locks the venue and enforces the capacity rule.
func checkVenue(ctx context.Context, r repository.Repos, venueID, capacity int) error {
	v, err := r.Venues.GetForUpdate(ctx, venueID)
	if errors.Is(err, repository.ErrNotFound) {
		return model.InvalidReference("venue_id", fmt.Sprintf("venue with id %d does not exist", venueID))
	}
	if err != nil {
		return err
	}
	if capacity > v.MaxCapacity {
		return model.Validation(map[string]string{
			"total_capacity": fmt.Sprintf("must not exceed venue capacity of %d", v.MaxCapacity),
		})
	}
	return nil
}

func eventFrom(in model.EventInput) model.Event {
	return model.Event{
		Name: in.Name, Description: in.Description, EventDate: in.EventDate,
		StartTime: in.StartTime, EndTime: in.EndTime, VenueID: in.VenueID,
		TotalCapacity: in.TotalCapacity, Status: in.Status,
	}
}

func (s *eventService) Create(ctx context.Context, in model.EventInput) (out *model.Event, err error) {
	f := validateEvent(&in)
	if f["event_date"] == "" && f["start_time"] == "" && s.clock.started(in.EventDate, in.StartTime) {
		f["event_date"] = "event must start in the future"
	}
	if in.Status != "" && in.Status != model.EventScheduled {
		f["status"] = "a new event must be SCHEDULED"
	}
	if err := f.err(); err != nil {
		return nil, err
	}
	e := eventFrom(in)
	e.Status = model.EventScheduled
	e.AvailableTickets = in.TotalCapacity
	err = s.store.WithTx(ctx, func(r repository.Repos) error {
		if err := checkVenue(ctx, r, in.VenueID, in.TotalCapacity); err != nil {
			return err
		}
		out, err = r.Events.Create(ctx, e)
		return err
	})
	return out, err
}

func (s *eventService) Get(ctx context.Context, id int) (*model.Event, error) {
	e, err := s.store.Repos().Events.Get(ctx, id)
	return e, notFound(err, "event", id)
}

func (s *eventService) List(ctx context.Context, f model.EventFilter, p model.Page) ([]model.Event, int, error) {
	errs := fieldErrors{}
	if f.Date != "" {
		if _, err := time.Parse(model.DateLayout, f.Date); err != nil {
			errs["date"] = "must be in YYYY-MM-DD format"
		}
	}
	if f.Status != "" && !validStatus(f.Status) {
		errs["status"] = "must be SCHEDULED, CANCELLED or COMPLETED"
	}
	if err := errs.err(); err != nil {
		return nil, 0, err
	}
	f.Today, f.NowTime = s.clock.todayAndTime()
	return s.store.Repos().Events.List(ctx, f, p)
}

func (s *eventService) Update(ctx context.Context, id int, in model.EventInput) (out *model.Event, err error) {
	if err := validateEvent(&in).err(); err != nil {
		return nil, err
	}
	err = s.store.WithTx(ctx, func(r repository.Repos) error {
		// Lock order is always venue, then event, to avoid deadlocks.
		if err := checkVenue(ctx, r, in.VenueID, in.TotalCapacity); err != nil {
			return err
		}
		current, err := r.Events.GetForUpdate(ctx, id)
		if err != nil {
			return notFound(err, "event", id)
		}
		if current.Status != model.EventScheduled {
			return model.Conflict("EVENT_CLOSED", "a cancelled or completed event cannot be modified")
		}
		next := eventFrom(in)
		next.ID = id
		if next.Status == "" {
			next.Status = current.Status
		}
		moved := next.EventDate != current.EventDate || next.StartTime != current.StartTime
		if moved && s.clock.started(next.EventDate, next.StartTime) {
			return model.Validation(map[string]string{"event_date": "event must start in the future"})
		}
		if next.Status == model.EventCompleted && !s.clock.started(next.EventDate, next.StartTime) {
			return model.Conflict("EVENT_NOT_STARTED", "an event cannot be completed before it starts")
		}
		sold := current.TotalCapacity - current.AvailableTickets
		if next.TotalCapacity < sold {
			return model.Conflict("CAPACITY_BELOW_SOLD",
				fmt.Sprintf("total_capacity cannot be lower than %d tickets already booked", sold))
		}
		next.AvailableTickets = next.TotalCapacity - sold
		if next.Status == model.EventCancelled {
			if err := r.Bookings.CancelAllByEvent(ctx, id); err != nil {
				return err
			}
			next.AvailableTickets = next.TotalCapacity
		}
		out, err = r.Events.Update(ctx, next)
		return err
	})
	return out, err
}

// Delete removes an event that has no confirmed bookings.
func (s *eventService) Delete(ctx context.Context, id int) error {
	return s.store.WithTx(ctx, func(r repository.Repos) error {
		if _, err := r.Events.GetForUpdate(ctx, id); err != nil {
			return notFound(err, "event", id)
		}
		n, err := r.Bookings.CountConfirmedByEvent(ctx, id)
		if err != nil {
			return err
		}
		if n > 0 {
			return model.Conflict("EVENT_HAS_BOOKINGS", "cancel the event or its bookings before deleting it")
		}
		if err := r.Bookings.DeleteByEvent(ctx, id); err != nil {
			return err
		}
		return r.Events.Delete(ctx, id)
	})
}

func (s *eventService) TicketReport(ctx context.Context, p model.Page) ([]model.EventTickets, int, error) {
	repos := s.store.Repos()
	events, total, err := repos.Events.List(ctx, model.EventFilter{}, p)
	if err != nil {
		return nil, 0, err
	}
	ids := make([]int, 0, len(events))
	for _, e := range events {
		ids = append(ids, e.ID)
	}
	sums, err := repos.Bookings.TicketsByEvents(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	out := make([]model.EventTickets, 0, len(events))
	for _, e := range events {
		out = append(out, model.EventTickets{EventID: e.ID, EventName: e.Name, TotalCapacity: e.TotalCapacity, TicketsBooked: sums[e.ID]})
	}
	return out, total, nil
}
