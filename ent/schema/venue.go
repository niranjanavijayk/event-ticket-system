package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Venue is a physical location that hosts events.
type Venue struct{ ent.Schema }

// Fields of the Venue.
func (Venue) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(150),
		field.String("address").NotEmpty().MaxLen(500),
		field.Int("max_capacity").Positive(),
		field.Time("created_at").Default(time.Now).Immutable().
			Annotations(entsql.DefaultExpr("CURRENT_TIMESTAMP")),
	}
}

// Edges of the Venue.
func (Venue) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("events", Event.Type).Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

// Annotations adds database CHECK constraints.
func (Venue) Annotations() []entSchemaAnnotation {
	return []entSchemaAnnotation{
		entsql.Checks(map[string]string{"venues_max_capacity_positive": "max_capacity > 0"}),
	}
}
