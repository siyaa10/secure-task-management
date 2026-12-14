package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Task struct {
	ent.Schema
}

func (Task) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").NotEmpty(),
		field.String("description").Optional(),
		field.Enum("status").
			Values("Pending", "In Progress", "Completed").
			Default("Pending"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("creator", User.Type).
			Ref("tasks").
			Unique().
			Required(),
	}
}
