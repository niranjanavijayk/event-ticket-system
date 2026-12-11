package repository

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"event-ticket-system/ent"
	"event-ticket-system/ent/event"
	"event-ticket-system/ent/predicate"
	"event-ticket-system/internal/model"
)

type eventRepo struct{ c *ent.Client }

// upcoming matches events that have not started yet.
func upcoming(today, nowTime string) predicate.Event {
	return event.Or(
		event.EventDateGT(parseDate(today)),
		event.And(event.EventDateEQ(parseDate(today)), event.StartTimeGT(parseClock(nowTime))),
	)
}

func (r *eventRepo) Create(ctx context.Context, e model.Event) (*model.Event, error) {
	row, err := r.c.Event.Create().
		SetName(e.Name).SetDescription(e.Description).
		SetEventDate(parseDate(e.EventDate)).
		SetStartTime(parseClock(e.StartTime)).SetEndTime(parseClock(e.EndTime)).
		SetVenueID(e.VenueID).SetTotalCapacity(e.TotalCapacity).
		SetAvailableTickets(e.AvailableTickets).SetStatus(event.Status(e.Status)).
		Save(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return r.Get(ctx, row.ID)
}

// Get eager-loads the venue.
func (r *eventRepo) Get(ctx context.Context, id int) (*model.Event, error) {
	row, err := r.c.Event.Query().Where(event.ID(id)).WithVenue().Only(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return toEvent(row), nil
}

func (r *eventRepo) GetForUpdate(ctx context.Context, id int) (*model.Event, error) {
	row, err := r.c.Event.Query().Where(event.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return toEvent(row), nil
}

func (r *eventRepo) List(ctx context.Context, f model.EventFilter, p model.Page) ([]model.Event, int, error) {
	q := r.c.Event.Query()
	if f.Search != "" {
		q = q.Where(event.NameContainsFold(f.Search))
	}
	if f.Date != "" {
		q = q.Where(event.EventDateEQ(parseDate(f.Date)))
	}
	if f.Status != "" {
		q = q.Where(event.StatusEQ(event.Status(f.Status)))
	}
	if f.VenueID > 0 {
		q = q.Where(event.VenueID(f.VenueID))
	}
	if f.UpcomingOnly {
		q = q.Where(upcoming(f.Today, f.NowTime), event.StatusEQ(event.Status(model.EventScheduled)))
	}
	if f.AvailableOnly {
		q = q.Where(event.AvailableTicketsGT(0))
	}
	if f.FullOnly {
		q = q.Where(event.AvailableTickets(0))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.WithVenue().
		Order(event.ByEventDate(), event.ByStartTime(), event.ByID()).
		Offset(p.Offset()).Limit(p.Size).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	out := make([]model.Event, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toEvent(row))
	}
	return out, total, nil
}

func (r *eventRepo) Update(ctx context.Context, e model.Event) (*model.Event, error) {
	_, err := r.c.Event.UpdateOneID(e.ID).
		SetName(e.Name).SetDescription(e.Description).
		SetEventDate(parseDate(e.EventDate)).
		SetStartTime(parseClock(e.StartTime)).SetEndTime(parseClock(e.EndTime)).
		SetVenueID(e.VenueID).SetTotalCapacity(e.TotalCapacity).
		SetAvailableTickets(e.AvailableTickets).SetStatus(event.Status(e.Status)).
		Save(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return r.Get(ctx, e.ID)
}

func (r *eventRepo) Delete(ctx context.Context, id int) error {
	return translate(r.c.Event.DeleteOneID(id).Exec(ctx))
}

func (r *eventRepo) CountByVenue(ctx context.Context, venueID int) (int, error) {
	return r.c.Event.Query().Where(event.VenueID(venueID)).Count(ctx)
}

func (r *eventRepo) MaxCapacityByVenue(ctx context.Context, venueID int) (int, error) {
	row, err := r.c.Event.Query().Where(event.VenueID(venueID)).
		Order(event.ByTotalCapacity(sql.OrderDesc())).First(ctx)
	if ent.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return row.TotalCapacity, nil
}

// ReserveTickets runs a single conditional UPDATE. PostgreSQL row locking makes
// concurrent callers re-check the condition, so tickets cannot be oversold.
func (r *eventRepo) ReserveTickets(ctx context.Context, id, qty int, today, nowTime string) (bool, error) {
	n, err := r.c.Event.Update().
		Where(
			event.ID(id),
			event.StatusEQ(event.Status(model.EventScheduled)),
			event.AvailableTicketsGTE(qty),
			upcoming(today, nowTime),
		).
		AddAvailableTickets(-qty).
		Save(ctx)
	return n == 1, err
}

func (r *eventRepo) ReleaseTickets(ctx context.Context, id, qty int) error {
	return translate(r.c.Event.UpdateOneID(id).AddAvailableTickets(qty).Exec(ctx))
}
