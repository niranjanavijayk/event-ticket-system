package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"event-ticket-system/internal/model"
	"event-ticket-system/internal/service"
)

// BookingHandler serves /bookings and related routes.
type BookingHandler struct{ svc service.BookingService }

// NewBookingHandler builds a BookingHandler.
func NewBookingHandler(svc service.BookingService) *BookingHandler { return &BookingHandler{svc} }

// Book handles POST /bookings.
func (h *BookingHandler) Book(c *gin.Context) {
	var in model.BookingInput
	if !decode(c, &in) {
		return
	}
	b, err := h.svc.Book(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusCreated, b)
}

func (h *BookingHandler) one(c *gin.Context, call func(context.Context, int) (*model.Booking, error)) {
	id, valid := pathID(c)
	if !valid {
		return
	}
	b, err := call(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusOK, b)
}

// Get handles GET /bookings/:id.
func (h *BookingHandler) Get(c *gin.Context) { h.one(c, h.svc.Get) }

// Cancel handles PATCH /bookings/:id/cancel.
func (h *BookingHandler) Cancel(c *gin.Context) { h.one(c, h.svc.Cancel) }

// List handles GET /bookings.
func (h *BookingHandler) List(c *gin.Context) {
	p, valid := pagination(c)
	if !valid {
		return
	}
	rows, total, err := h.svc.List(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	list(c, rows, p, total)
}

func (h *BookingHandler) listBy(c *gin.Context, call func(context.Context, int, model.Page) ([]model.Booking, int, error)) {
	id, valid := pathID(c)
	if !valid {
		return
	}
	p, valid := pagination(c)
	if !valid {
		return
	}
	rows, total, err := call(c.Request.Context(), id, p)
	if err != nil {
		writeError(c, err)
		return
	}
	list(c, rows, p, total)
}

// ByAttendee handles GET /attendees/:id/bookings.
func (h *BookingHandler) ByAttendee(c *gin.Context) { h.listBy(c, h.svc.ListByAttendee) }

// ByEvent handles GET /events/:id/bookings.
func (h *BookingHandler) ByEvent(c *gin.Context) { h.listBy(c, h.svc.ListByEvent) }

// TopAttendees handles GET /reports/top-attendees.
func (h *BookingHandler) TopAttendees(c *gin.Context) {
	rows, err := h.svc.TopAttendees(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusOK, rows)
}
