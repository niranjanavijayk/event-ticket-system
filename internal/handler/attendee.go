package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"event-ticket-system/internal/model"
	"event-ticket-system/internal/service"
)

// AttendeeHandler serves /attendees.
type AttendeeHandler struct{ svc service.AttendeeService }

// NewAttendeeHandler builds an AttendeeHandler.
func NewAttendeeHandler(svc service.AttendeeService) *AttendeeHandler { return &AttendeeHandler{svc} }

// Register handles POST /attendees.
func (h *AttendeeHandler) Register(c *gin.Context) {
	var in model.AttendeeInput
	if !decode(c, &in) {
		return
	}
	a, err := h.svc.Register(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusCreated, a)
}

// List handles GET /attendees.
func (h *AttendeeHandler) List(c *gin.Context) {
	p, valid := pagination(c)
	if !valid {
		return
	}
	rows, total, err := h.svc.List(c.Request.Context(), p, c.Query("search"))
	if err != nil {
		writeError(c, err)
		return
	}
	list(c, rows, p, total)
}

// Get handles GET /attendees/:id.
func (h *AttendeeHandler) Get(c *gin.Context) {
	id, valid := pathID(c)
	if !valid {
		return
	}
	a, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusOK, a)
}

// Update handles PUT /attendees/:id.
func (h *AttendeeHandler) Update(c *gin.Context) {
	id, valid := pathID(c)
	if !valid {
		return
	}
	var in model.AttendeeInput
	if !decode(c, &in) {
		return
	}
	a, err := h.svc.Update(c.Request.Context(), id, in)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusOK, a)
}
