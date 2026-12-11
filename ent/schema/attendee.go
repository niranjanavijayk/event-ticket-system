package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Attendee is a person who can book tickets.
type Attendee struct{ ent.Schema }

// Fields of the Attendee.
func (Attendee) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(100),
		field.String("email").NotEmpty().MaxLen(254).Unique(),
		field.String("phone").NotEmpty().MaxLen(20),
		field.Time("registered_at").Default(time.Now).Immutable().
			Annotations(entsql.DefaultExpr("CURRENT_TIMESTAMP")),
	}
}

// Edges of the Attendee.
func (Attendee) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("bookings", Booking.Type).Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}
