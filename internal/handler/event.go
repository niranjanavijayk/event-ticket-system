package handler

import (
	"math"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"event-ticket-system/internal/model"
	"event-ticket-system/internal/service"
)

// EventHandler serves /events.
type EventHandler struct{ svc service.EventService }

// NewEventHandler builds an EventHandler.
func NewEventHandler(svc service.EventService) *EventHandler { return &EventHandler{svc} }

// Create handles POST /events.
func (h *EventHandler) Create(c *gin.Context) {
	var in model.EventInput
	if !decode(c, &in) {
		return
	}
	e, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusCreated, e)
}

func (h *EventHandler) listWith(c *gin.Context, preset model.EventFilter) {
	p, valid := pagination(c)
	if !valid {
		return
	}
	venueID, valid := queryInt(c, "venue_id", 0, math.MaxInt32)
	if !valid {
		return
	}
	preset.Search = c.Query("search")
	preset.Date = c.Query("date")
	preset.Status = strings.ToUpper(c.Query("status"))
	preset.VenueID = venueID
	rows, total, err := h.svc.List(c.Request.Context(), preset, p)
	if err != nil {
		writeError(c, err)
		return
	}
	list(c, rows, p, total)
}

// List handles GET /events.
func (h *EventHandler) List(c *gin.Context) { h.listWith(c, model.EventFilter{}) }

// Upcoming handles GET /events/upcoming.
func (h *EventHandler) Upcoming(c *gin.Context) {
	h.listWith(c, model.EventFilter{UpcomingOnly: true})
}

// Available handles GET /events/available.
func (h *EventHandler) Available(c *gin.Context) {
	h.listWith(c, model.EventFilter{UpcomingOnly: true, AvailableOnly: true})
}

// Full handles GET /events/full.
func (h *EventHandler) Full(c *gin.Context) { h.listWith(c, model.EventFilter{FullOnly: true}) }

// Get handles GET /events/:id.
func (h *EventHandler) Get(c *gin.Context) {
	id, valid := pathID(c)
	if !valid {
		return
	}
	e, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusOK, e)
}

// Update handles PUT /events/:id.
func (h *EventHandler) Update(c *gin.Context) {
	id, valid := pathID(c)
	if !valid {
		return
	}
	var in model.EventInput
	if !decode(c, &in) {
		return
	}
	e, err := h.svc.Update(c.Request.Context(), id, in)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusOK, e)
}

// Delete handles DELETE /events/:id.
func (h *EventHandler) Delete(c *gin.Context) {
	id, valid := pathID(c)
	if !valid {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// TicketReport handles GET /reports/tickets-per-event.
func (h *EventHandler) TicketReport(c *gin.Context) {
	p, valid := pagination(c)
	if !valid {
		return
	}
	rows, total, err := h.svc.TicketReport(c.Request.Context(), p)
	if err != nil {
		writeError(c, err)
		return
	}
	list(c, rows, p, total)
}
