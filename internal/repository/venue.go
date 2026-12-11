package repository

import (
	"context"

	"event-ticket-system/ent"
	"event-ticket-system/ent/venue"
	"event-ticket-system/internal/model"
)

type venueRepo struct{ c *ent.Client }

func (r *venueRepo) Create(ctx context.Context, in model.VenueInput) (*model.Venue, error) {
	v, err := r.c.Venue.Create().SetName(in.Name).SetAddress(in.Address).SetMaxCapacity(in.MaxCapacity).Save(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return toVenue(v), nil
}

func (r *venueRepo) Get(ctx context.Context, id int) (*model.Venue, error) {
	v, err := r.c.Venue.Get(ctx, id)
	if err != nil {
		return nil, translate(err)
	}
	return toVenue(v), nil
}

func (r *venueRepo) GetForUpdate(ctx context.Context, id int) (*model.Venue, error) {
	v, err := r.c.Venue.Query().Where(venue.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return toVenue(v), nil
}

func (r *venueRepo) List(ctx context.Context, p model.Page, search string) ([]model.Venue, int, error) {
	q := r.c.Venue.Query()
	if search != "" {
		q = q.Where(venue.NameContainsFold(search))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.Order(venue.ByID()).Offset(p.Offset()).Limit(p.Size).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	out := make([]model.Venue, 0, len(rows))
	for _, v := range rows {
		out = append(out, *toVenue(v))
	}
	return out, total, nil
}

func (r *venueRepo) Update(ctx context.Context, id int, in model.VenueInput) (*model.Venue, error) {
	v, err := r.c.Venue.UpdateOneID(id).SetName(in.Name).SetAddress(in.Address).SetMaxCapacity(in.MaxCapacity).Save(ctx)
	if err != nil {
		return nil, translate(err)
	}
	return toVenue(v), nil
}

func (r *venueRepo) Delete(ctx context.Context, id int) error {
	return translate(r.c.Venue.DeleteOneID(id).Exec(ctx))
}
