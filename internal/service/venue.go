package service

import (
	"context"
	"fmt"

	"event-ticket-system/internal/model"
	"event-ticket-system/internal/repository"
)

// VenueService manages venues.
type VenueService interface {
	Create(ctx context.Context, in model.VenueInput) (*model.Venue, error)
	Get(ctx context.Context, id int) (*model.Venue, error)
	List(ctx context.Context, p model.Page, search string) ([]model.Venue, int, error)
	Update(ctx context.Context, id int, in model.VenueInput) (*model.Venue, error)
	Delete(ctx context.Context, id int) error
}

type venueService struct{ store repository.Store }

// NewVenueService builds a VenueService.
func NewVenueService(store repository.Store) VenueService { return &venueService{store} }

func validateVenue(in *model.VenueInput) error {
	trim(&in.Name, &in.Address)
	f := fieldErrors{}
	f.text("name", in.Name, 150)
	f.text("address", in.Address, 500)
	f.positive("max_capacity", in.MaxCapacity)
	return f.err()
}

func (s *venueService) Create(ctx context.Context, in model.VenueInput) (*model.Venue, error) {
	if err := validateVenue(&in); err != nil {
		return nil, err
	}
	return s.store.Repos().Venues.Create(ctx, in)
}

func (s *venueService) Get(ctx context.Context, id int) (*model.Venue, error) {
	v, err := s.store.Repos().Venues.Get(ctx, id)
	return v, notFound(err, "venue", id)
}

func (s *venueService) List(ctx context.Context, p model.Page, search string) ([]model.Venue, int, error) {
	return s.store.Repos().Venues.List(ctx, p, search)
}

func (s *venueService) Update(ctx context.Context, id int, in model.VenueInput) (out *model.Venue, err error) {
	if err := validateVenue(&in); err != nil {
		return nil, err
	}
	err = s.store.WithTx(ctx, func(r repository.Repos) error {
		if _, err := r.Venues.GetForUpdate(ctx, id); err != nil {
			return notFound(err, "venue", id)
		}
		largest, err := r.Events.MaxCapacityByVenue(ctx, id)
		if err != nil {
			return err
		}
		if in.MaxCapacity < largest {
			return model.Conflict("CAPACITY_BELOW_EVENT",
				fmt.Sprintf("max_capacity cannot be lower than %d, the capacity of an existing event at this venue", largest))
		}
		out, err = r.Venues.Update(ctx, id, in)
		return err
	})
	return out, err
}

func (s *venueService) Delete(ctx context.Context, id int) error {
	return s.store.WithTx(ctx, func(r repository.Repos) error {
		if _, err := r.Venues.GetForUpdate(ctx, id); err != nil {
			return notFound(err, "venue", id)
		}
		n, err := r.Events.CountByVenue(ctx, id)
		if err != nil {
			return err
		}
		if n > 0 {
			return model.Conflict("VENUE_IN_USE", "venue has events and cannot be deleted")
		}
		return r.Venues.Delete(ctx, id)
	})
}
