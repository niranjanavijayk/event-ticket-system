// Command server runs the Event Management and Ticket Booking API.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"
	_ "time/tzdata" // embed time zones for minimal containers and Windows

	"event-ticket-system/internal/config"
	"event-ticket-system/internal/database"
	"event-ticket-system/internal/handler"
	"event-ticket-system/internal/repository"
	"event-ticket-system/internal/router"
	"event-ticket-system/internal/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()
	ctx := context.Background()

	loc, err := time.LoadLocation(cfg.TimeZone)
	if err != nil {
		return err
	}
	client, db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer client.Close()
	if cfg.AutoMigrate {
		if err := client.Schema.Create(ctx); err != nil {
			return err
		}
	}

	// Dependency injection: repository -> service -> handler.
	store := repository.NewStore(client)
	clock := service.Clock(func() time.Time { return time.Now().In(loc) })
	engine, err := router.New(cfg, router.Handlers{
		Venue:    handler.NewVenueHandler(service.NewVenueService(store)),
		Event:    handler.NewEventHandler(service.NewEventService(store, clock)),
		Attendee: handler.NewAttendeeHandler(service.NewAttendeeService(store)),
		Booking:  handler.NewBookingHandler(service.NewBookingService(store, clock)),
	}, db.PingContext)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	slog.Info("server listening", "port", cfg.Port)
	return server.ListenAndServe()
}
