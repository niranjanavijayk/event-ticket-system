package model

// VenueInput is the body for creating or replacing a venue.
type VenueInput struct {
	Name        string `json:"name" binding:"required"`
	Address     string `json:"address" binding:"required"`
	MaxCapacity int    `json:"max_capacity" binding:"required"`
}

// EventInput is the body for creating or replacing an event.
type EventInput struct {
	Name          string `json:"name" binding:"required"`
	Description   string `json:"description"`
	EventDate     string `json:"event_date" binding:"required"`
	StartTime     string `json:"start_time" binding:"required"`
	EndTime       string `json:"end_time" binding:"required"`
	VenueID       int    `json:"venue_id" binding:"required"`
	TotalCapacity int    `json:"total_capacity" binding:"required"`
	Status        string `json:"status"`
}

// AttendeeInput is the body for registering or updating an attendee.
type AttendeeInput struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required"`
	Phone string `json:"phone" binding:"required"`
}

// BookingInput is the body for booking tickets.
type BookingInput struct {
	AttendeeID int `json:"attendee_id" binding:"required"`
	EventID    int `json:"event_id" binding:"required"`
	Quantity   int `json:"quantity" binding:"required"`
}

// Page holds pagination settings.
type Page struct {
	Number int
	Size   int
}

// Offset returns the number of rows to skip.
func (p Page) Offset() int { return (p.Number - 1) * p.Size }

// EventFilter narrows an event listing.
type EventFilter struct {
	Search        string
	Date          string
	Status        string
	VenueID       int
	UpcomingOnly  bool
	AvailableOnly bool
	FullOnly      bool
	// Today and NowTime are filled in by the service for "upcoming" queries.
	Today   string
	NowTime string
}
