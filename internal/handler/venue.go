package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"event-ticket-system/internal/model"
	"event-ticket-system/internal/service"
)

// VenueHandler serves /venues.
type VenueHandler struct{ svc service.VenueService }

// NewVenueHandler builds a VenueHandler.
func NewVenueHandler(svc service.VenueService) *VenueHandler { return &VenueHandler{svc} }

// Create handles POST /venues.
func (h *VenueHandler) Create(c *gin.Context) {
	var in model.VenueInput
	if !decode(c, &in) {
		return
	}
	v, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusCreated, v)
}

// List handles GET /venues.
func (h *VenueHandler) List(c *gin.Context) {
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

// Get handles GET /venues/:id.
func (h *VenueHandler) Get(c *gin.Context) {
	id, valid := pathID(c)
	if !valid {
		return
	}
	v, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusOK, v)
}

// Update handles PUT /venues/:id.
func (h *VenueHandler) Update(c *gin.Context) {
	id, valid := pathID(c)
	if !valid {
		return
	}
	var in model.VenueInput
	if !decode(c, &in) {
		return
	}
	v, err := h.svc.Update(c.Request.Context(), id, in)
	if err != nil {
		writeError(c, err)
		return
	}
	ok(c, http.StatusOK, v)
}

// Delete handles DELETE /venues/:id.
func (h *VenueHandler) Delete(c *gin.Context) {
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
