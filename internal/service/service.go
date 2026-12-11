// Package service holds all business rules.
package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"event-ticket-system/internal/model"
	"event-ticket-system/internal/repository"
)

// Clock returns the current time in the application's time zone.
type Clock func() time.Time

func (c Clock) todayAndTime() (string, string) {
	now := c()
	return now.Format(model.DateLayout), now.Format(model.TimeLayout)
}

// started reports whether an event has already begun.
func (c Clock) started(date, start string) bool {
	today, now := c.todayAndTime()
	return date < today || (date == today && start <= now)
}

// notFound turns a repository miss into a client-facing 404.
func notFound(err error, resource string, id int) error {
	if errors.Is(err, repository.ErrNotFound) {
		return model.NotFound(resource, id)
	}
	return err
}

type fieldErrors map[string]string

func (f fieldErrors) text(name, value string, max int) {
	switch {
	case value == "":
		f[name] = "is required"
	case utf8.RuneCountInString(value) > max:
		f[name] = "is too long"
	}
}

func (f fieldErrors) positive(name string, value int) {
	if value <= 0 {
		f[name] = "is required and must be greater than 0"
	}
}

func (f fieldErrors) err() error {
	if len(f) == 0 {
		return nil
	}
	return model.Validation(f)
}

func trim(values ...*string) {
	for _, v := range values {
		*v = strings.TrimSpace(*v)
	}
}

// exists is a helper for parent-resource checks.
func exists[T any](ctx context.Context, get func(context.Context, int) (*T, error), resource string, id int) error {
	_, err := get(ctx, id)
	return notFound(err, resource, id)
}
