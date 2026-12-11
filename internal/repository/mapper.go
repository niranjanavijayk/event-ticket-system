package repository

import (
	"time"

	"event-ticket-system/ent"
	"event-ticket-system/internal/model"
)

func toVenue(v *ent.Venue) *model.Venue {
	return &model.Venue{ID: v.ID, Name: v.Name, Address: v.Address, MaxCapacity: v.MaxCapacity, CreatedAt: v.CreatedAt.UTC()}
}

func toEvent(e *ent.Event) *model.Event {
	m := &model.Event{
		ID: e.ID, Name: e.Name, Description: e.Description,
		EventDate: e.EventDate.Format(model.DateLayout),
		StartTime: e.StartTime.Format(model.TimeLayout),
		EndTime:   e.EndTime.Format(model.TimeLayout),
		VenueID:   e.VenueID, TotalCapacity: e.TotalCapacity, AvailableTickets: e.AvailableTickets,
		Status: string(e.Status), CreatedAt: e.CreatedAt.UTC(), UpdatedAt: e.UpdatedAt.UTC(),
	}
	if e.Edges.Venue != nil {
		m.Venue = toVenue(e.Edges.Venue)
	}
	return m
}

func toAttendee(a *ent.Attendee) *model.Attendee {
	return &model.Attendee{ID: a.ID, Name: a.Name, Email: a.Email, Phone: a.Phone, RegisteredAt: a.RegisteredAt.UTC()}
}

func toBooking(b *ent.Booking) *model.Booking {
	m := &model.Booking{
		ID: b.ID, AttendeeID: b.AttendeeID, EventID: b.EventID, Quantity: b.Quantity,
		Status: string(b.Status), BookedAt: b.BookedAt.UTC(), CancelledAt: utc(b.CancelledAt),
	}
	if b.Edges.Attendee != nil {
		m.Attendee = toAttendee(b.Edges.Attendee)
	}
	if b.Edges.Event != nil {
		m.Event = toEvent(b.Edges.Event)
	}
	return m
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

// parseDate and parseClock receive values already validated by the service.
func parseDate(s string) time.Time {
	t, _ := time.Parse(model.DateLayout, s)
	return t
}

// parseClock uses a fixed dummy date; only hour and minute are stored.
func parseClock(s string) time.Time {
	t, _ := time.Parse(model.TimeLayout, s)
	return time.Date(2000, 1, 1, t.Hour(), t.Minute(), 0, 0, time.UTC)
}
