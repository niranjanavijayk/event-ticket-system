package repository

import (
	"context"

	"event-ticket-system/ent"
	"event-ticket-system/ent/attendee"
	"event-ticket-system/internal/model"
)

type attendeeRepo struct{ c *ent.Client }

func (r *attendeeRepo) Create(ctx context.Context, in model.AttendeeInput) (*model.Attendee, error) {
	a, err := r.c.Attendee.Create().SetName(in.Name).SetEmail(in.Email).SetPhone(in.Phone).Save(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return toAttendee(a), nil
}

func (r *attendeeRepo) Get(ctx context.Context, id int) (*model.Attendee, error) {
	a, err := r.c.Attendee.Get(ctx, id)
	if err != nil {
		return nil, translate(err)
	}
	return toAttendee(a), nil
}

func (r *attendeeRepo) List(ctx context.Context, p model.Page, search string) ([]model.Attendee, int, error) {
	q := r.c.Attendee.Query()
	if search != "" {
		q = q.Where(attendee.Or(attendee.NameContainsFold(search), attendee.EmailContainsFold(search)))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.Order(attendee.ByID()).Offset(p.Offset()).Limit(p.Size).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	out := make([]model.Attendee, 0, len(rows))
	for _, a := range rows {
		out = append(out, *toAttendee(a))
	}
	return out, total, nil
}

func (r *attendeeRepo) Update(ctx context.Context, id int, in model.AttendeeInput) (*model.Attendee, error) {
	a, err := r.c.Attendee.UpdateOneID(id).SetName(in.Name).SetEmail(in.Email).SetPhone(in.Phone).Save(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return toAttendee(a), nil
}
