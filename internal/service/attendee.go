package service

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"strings"

	"event-ticket-system/internal/model"
	"event-ticket-system/internal/repository"
)

// AttendeeService manages attendees.
type AttendeeService interface {
	Register(ctx context.Context, in model.AttendeeInput) (*model.Attendee, error)
	Get(ctx context.Context, id int) (*model.Attendee, error)
	List(ctx context.Context, p model.Page, search string) ([]model.Attendee, int, error)
	Update(ctx context.Context, id int, in model.AttendeeInput) (*model.Attendee, error)
}

type attendeeService struct{ store repository.Store }

// NewAttendeeService builds an AttendeeService.
func NewAttendeeService(store repository.Store) AttendeeService { return &attendeeService{store} }

var phonePattern = regexp.MustCompile(`^\+?[0-9]{7,15}$`)

func validEmail(s string) bool {
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return false
	}
	at := strings.LastIndex(s, "@")
	domain := s[at+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}

func validateAttendee(in *model.AttendeeInput) error {
	trim(&in.Name, &in.Email, &in.Phone)
	// Emails are stored in lower case so uniqueness ignores case.
	in.Email = strings.ToLower(in.Email)
	f := fieldErrors{}
	f.text("name", in.Name, 100)
	f.text("email", in.Email, 254)
	if f["email"] == "" && !validEmail(in.Email) {
		f["email"] = "is not a valid email address"
	}
	if !phonePattern.MatchString(in.Phone) {
		f["phone"] = "is required: 7 to 15 digits with an optional leading +"
	}
	return f.err()
}

func duplicateEmail(err error) error {
	if errors.Is(err, repository.ErrDuplicate) {
		return model.Conflict("DUPLICATE_EMAIL", "an attendee with this email is already registered")
	}
	return err
}

func (s *attendeeService) Register(ctx context.Context, in model.AttendeeInput) (*model.Attendee, error) {
	if err := validateAttendee(&in); err != nil {
		return nil, err
	}
	a, err := s.store.Repos().Attendees.Create(ctx, in)
	return a, duplicateEmail(err)
}

func (s *attendeeService) Get(ctx context.Context, id int) (*model.Attendee, error) {
	a, err := s.store.Repos().Attendees.Get(ctx, id)
	return a, notFound(err, "attendee", id)
}

func (s *attendeeService) List(ctx context.Context, p model.Page, search string) ([]model.Attendee, int, error) {
	return s.store.Repos().Attendees.List(ctx, p, search)
}

func (s *attendeeService) Update(ctx context.Context, id int, in model.AttendeeInput) (*model.Attendee, error) {
	if err := validateAttendee(&in); err != nil {
		return nil, err
	}
	a, err := s.store.Repos().Attendees.Update(ctx, id, in)
	return a, notFound(duplicateEmail(err), "attendee", id)
}
