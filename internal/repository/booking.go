package repository

import (
	"context"
	"time"

	"event-ticket-system/ent"
	"event-ticket-system/ent/booking"
	"event-ticket-system/internal/model"
)

type bookingRepo struct{ c *ent.Client }

func confirmed() booking.Status { return booking.Status(model.BookingConfirmed) }
func cancelled() booking.Status { return booking.Status(model.BookingCancelled) }

// withRelations eager-loads the attendee, event and venue.
func withRelations(q *ent.BookingQuery) *ent.BookingQuery {
	return q.WithAttendee().WithEvent(func(eq *ent.EventQuery) { eq.WithVenue() })
}

func (r *bookingRepo) Create(ctx context.Context, in model.BookingInput) (*model.Booking, error) {
	b, err := r.c.Booking.Create().SetAttendeeID(in.AttendeeID).SetEventID(in.EventID).SetQuantity(in.Quantity).Save(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return r.Get(ctx, b.ID)
}

func (r *bookingRepo) Get(ctx context.Context, id int) (*model.Booking, error) {
	b, err := withRelations(r.c.Booking.Query().Where(booking.ID(id))).Only(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return toBooking(b), nil
}

func (r *bookingRepo) List(ctx context.Context, attendeeID, eventID int, p model.Page) ([]model.Booking, int, error) {
	q := r.c.Booking.Query()
	if attendeeID > 0 {
		q = q.Where(booking.AttendeeID(attendeeID))
	}
	if eventID > 0 {
		q = q.Where(booking.EventID(eventID))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := withRelations(q).Order(booking.ByID()).Offset(p.Offset()).Limit(p.Size).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	out := make([]model.Booking, 0, len(rows))
	for _, b := range rows {
		out = append(out, *toBooking(b))
	}
	return out, total, nil
}

func (r *bookingRepo) Cancel(ctx context.Context, id int) (bool, error) {
	n, err := r.c.Booking.Update().
		Where(booking.ID(id), booking.StatusEQ(confirmed())).
		SetStatus(cancelled()).SetCancelledAt(time.Now()).Save(ctx)
	return n == 1, err
}

func (r *bookingRepo) CountConfirmedByEvent(ctx context.Context, eventID int) (int, error) {
	return r.c.Booking.Query().Where(booking.EventID(eventID), booking.StatusEQ(confirmed())).Count(ctx)
}

func (r *bookingRepo) CancelAllByEvent(ctx context.Context, eventID int) error {
	_, err := r.c.Booking.Update().
		Where(booking.EventID(eventID), booking.StatusEQ(confirmed())).
		SetStatus(cancelled()).SetCancelledAt(time.Now()).Save(ctx)
	return err
}

func (r *bookingRepo) DeleteByEvent(ctx context.Context, eventID int) error {
	_, err := r.c.Booking.Delete().Where(booking.EventID(eventID)).Exec(ctx)
	return err
}

func (r *bookingRepo) TicketsByEvents(ctx context.Context, eventIDs []int) (map[int]int, error) {
	out := map[int]int{}
	if len(eventIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		EventID int `json:"event_id"`
		Total   int `json:"total"`
	}
	err := r.c.Booking.Query().
		Where(booking.EventIDIn(eventIDs...), booking.StatusEQ(confirmed())).
		GroupBy(booking.FieldEventID).
		Aggregate(ent.As(ent.Sum(booking.FieldQuantity), "total")).
		Scan(ctx, &rows)
	for _, row := range rows {
		out[row.EventID] = row.Total
	}
	return out, err
}

func (r *bookingRepo) TicketsByAttendee(ctx context.Context) (map[int]int, error) {
	var rows []struct {
		AttendeeID int `json:"attendee_id"`
		Total      int `json:"total"`
	}
	err := r.c.Booking.Query().
		Where(booking.StatusEQ(confirmed())).
		GroupBy(booking.FieldAttendeeID).
		Aggregate(ent.As(ent.Sum(booking.FieldQuantity), "total")).
		Scan(ctx, &rows)
	out := make(map[int]int, len(rows))
	for _, row := range rows {
		out[row.AttendeeID] = row.Total
	}
	return out, err
}
