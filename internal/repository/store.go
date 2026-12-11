package repository

import (
	"context"
	"errors"
	"fmt"

	"event-ticket-system/ent"
)

type entStore struct{ client *ent.Client }

// NewStore returns an Ent-backed Store.
func NewStore(client *ent.Client) Store { return &entStore{client: client} }

func reposFor(c *ent.Client) Repos {
	return Repos{
		Venues:    &venueRepo{c},
		Events:    &eventRepo{c},
		Attendees: &attendeeRepo{c},
		Bookings:  &bookingRepo{c},
	}
}

func (s *entStore) Repos() Repos { return reposFor(s.client) }

func (s *entStore) WithTx(ctx context.Context, fn func(Repos) error) (err error) {
	tx, err := s.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if v := recover(); v != nil {
			_ = tx.Rollback()
			panic(v)
		}
	}()
	if err := fn(reposFor(tx.Client())); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return errors.Join(err, fmt.Errorf("rollback: %w", rbErr))
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// translate converts Ent errors into repository errors.
func translate(err error) error {
	switch {
	case err == nil:
		return nil
	case ent.IsNotFound(err):
		return ErrNotFound
	case ent.IsConstraintError(err):
		return fmt.Errorf("%w: %v", ErrDuplicate, err)
	default:
		return err
	}
}
