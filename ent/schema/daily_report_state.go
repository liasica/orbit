package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// DailyReportState 日报状态表
// 永远只有 0 或 1 行, 用于记录上一次日报发送时间
type DailyReportState struct {
	ent.Schema
}

// Annotations of the DailyReportState.
func (DailyReportState) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "daily_report_state"},
		entsql.WithComments(true),
	}
}

// Fields of the DailyReportState.
func (DailyReportState) Fields() []ent.Field {
	return []ent.Field{
		field.Time("last_sent_at").Optional().Nillable().Comment("上一次日报发送时间"),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the DailyReportState.
func (DailyReportState) Edges() []ent.Edge {
	return nil
}
