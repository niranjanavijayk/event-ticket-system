// Package router wires routes to handlers.
package router

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"event-ticket-system/internal/config"
	"event-ticket-system/internal/handler"
	"event-ticket-system/internal/middleware"
)

// Handlers groups all HTTP handlers.
type Handlers struct {
	Venue    *handler.VenueHandler
	Event    *handler.EventHandler
	Attendee *handler.AttendeeHandler
	Booking  *handler.BookingHandler
}

// New builds the Gin engine. ping checks database connectivity.
func New(cfg config.Config, h Handlers, ping func(context.Context) error) (*gin.Engine, error) {
	r := gin.New()
	// Do not trust X-Forwarded-For, so clients cannot spoof their IP.
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, err
	}
	r.HandleMethodNotAllowed = true
	r.Use(middleware.RequestLogger(), gin.Recovery(), middleware.Security(1<<20))

	errorJSON := func(status int, code, msg string) gin.HandlerFunc {
		return func(c *gin.Context) { c.JSON(status, gin.H{"error": gin.H{"code": code, "message": msg}}) }
	}
	r.NoRoute(errorJSON(http.StatusNotFound, "ROUTE_NOT_FOUND", "route not found"))
	r.NoMethod(errorJSON(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed"))

	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/ready", func(c *gin.Context) {
		if err := ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "database unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	api := r.Group("/api/v1", middleware.RateLimit(cfg.RateLimitPerMinute), middleware.APIKey(cfg.APIKey))

	venues := api.Group("/venues")
	venues.POST("", h.Venue.Create)
	venues.GET("", h.Venue.List)
	venues.GET("/:id", h.Venue.Get)
	venues.PUT("/:id", h.Venue.Update)
	venues.DELETE("/:id", h.Venue.Delete)

	events := api.Group("/events")
	events.POST("", h.Event.Create)
	events.GET("", h.Event.List)
	events.GET("/upcoming", h.Event.Upcoming)
	events.GET("/available", h.Event.Available)
	events.GET("/full", h.Event.Full)
	events.GET("/:id", h.Event.Get)
	events.PUT("/:id", h.Event.Update)
	events.DELETE("/:id", h.Event.Delete)
	events.GET("/:id/bookings", h.Booking.ByEvent)

	attendees := api.Group("/attendees")
	attendees.POST("", h.Attendee.Register)
	attendees.GET("", h.Attendee.List)
	attendees.GET("/:id", h.Attendee.Get)
	attendees.PUT("/:id", h.Attendee.Update)
	attendees.GET("/:id/bookings", h.Booking.ByAttendee)

	bookings := api.Group("/bookings")
	bookings.POST("", h.Booking.Book)
	bookings.GET("", h.Booking.List)
	bookings.GET("/:id", h.Booking.Get)
	bookings.PATCH("/:id/cancel", h.Booking.Cancel)

	reports := api.Group("/reports")
	reports.GET("/tickets-per-event", h.Event.TicketReport)
	reports.GET("/top-attendees", h.Booking.TopAttendees)

	return r, nil
}
