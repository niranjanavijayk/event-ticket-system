package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Event is a scheduled happening at a venue.
type Event struct{ ent.Schema }

// Fields of the Event.
func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(200),
		field.Text("description").Default(""),
		field.Time("event_date").SchemaType(map[string]string{dialect.Postgres: "date"}),
		field.Time("start_time").SchemaType(map[string]string{dialect.Postgres: "time"}),
		field.Time("end_time").SchemaType(map[string]string{dialect.Postgres: "time"}),
		field.Int("venue_id"),
		field.Int("total_capacity").Positive(),
		field.Int("available_tickets").NonNegative(),
		field.Enum("status").Values("SCHEDULED", "CANCELLED", "COMPLETED").Default("SCHEDULED"),
		field.Time("created_at").Default(time.Now).Immutable().
			Annotations(entsql.DefaultExpr("CURRENT_TIMESTAMP")),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).
			Annotations(entsql.DefaultExpr("CURRENT_TIMESTAMP")),
	}
}

// Edges of the Event.
func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("venue", Venue.Type).Ref("events").Field("venue_id").Unique().Required(),
		edge.To("bookings", Booking.Type).Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

// Indexes of the Event.
func (Event) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("event_date", "status"),
		index.Fields("venue_id"),
	}
}

// Annotations adds database CHECK constraints.
func (Event) Annotations() []entSchemaAnnotation {
	return []entSchemaAnnotation{
		entsql.Checks(map[string]string{
			"events_total_capacity_positive": "total_capacity > 0",
			"events_available_in_range":      "available_tickets >= 0 AND available_tickets <= total_capacity",
			"events_end_after_start":         "end_time > start_time",
			"events_status_valid":            "status IN ('SCHEDULED', 'CANCELLED', 'COMPLETED')",
		}),
	}
}
