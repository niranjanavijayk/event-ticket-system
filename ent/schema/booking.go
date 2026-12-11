package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Booking links an attendee to an event with a ticket quantity.
type Booking struct{ ent.Schema }

// Fields of the Booking.
func (Booking) Fields() []ent.Field {
	return []ent.Field{
		field.Int("attendee_id").Immutable(),
		field.Int("event_id").Immutable(),
		field.Int("quantity").Positive().Immutable(),
		field.Enum("status").Values("CONFIRMED", "CANCELLED").Default("CONFIRMED"),
		field.Time("booked_at").Default(time.Now).Immutable().
			Annotations(entsql.DefaultExpr("CURRENT_TIMESTAMP")),
		field.Time("cancelled_at").Optional().Nillable(),
	}
}

// Edges of the Booking.
func (Booking) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("attendee", Attendee.Type).Ref("bookings").Field("attendee_id").Unique().Required().Immutable(),
		edge.From("event", Event.Type).Ref("bookings").Field("event_id").Unique().Required().Immutable(),
	}
}

// Indexes of the Booking.
func (Booking) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("attendee_id"),
		index.Fields("event_id", "status"),
	}
}

// Annotations adds database CHECK constraints.
func (Booking) Annotations() []entSchemaAnnotation {
	return []entSchemaAnnotation{
		entsql.Checks(map[string]string{
			"bookings_quantity_positive": "quantity > 0",
			"bookings_status_valid":      "status IN ('CONFIRMED', 'CANCELLED')",
		}),
	}
}
