// Package m_outbox provides the database model for the outbox_events table.
package m_outbox

import (
	"time"

	"cloud.google.com/go/spanner"
)

// Data represents a row in the outbox_events table.
type Data struct {
	EventID     string
	EventType   string
	AggregateID string
	Payload     string // JSON-encoded payload
	Status      string
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

// Event statuses.
const (
	StatusPending   = "PENDING"
	StatusProcessed = "PROCESSED"
)

// Facade provides typed mutation builders for the outbox_events table.
type Facade struct {
	table string
}

// NewFacade creates a new outbox_events table facade.
func NewFacade() *Facade {
	return &Facade{table: TableName}
}

// InsertMut creates an insert mutation for the outbox_events table.
func (f *Facade) InsertMut(d *Data) *spanner.Mutation {
	cols := []string{
		EventID, EventType, AggregateID,
		Payload, Status, CreatedAt, ProcessedAt,
	}

	vals := []interface{}{
		d.EventID, d.EventType, d.AggregateID,
		d.Payload, d.Status, d.CreatedAt, d.ProcessedAt,
	}

	return spanner.Insert(f.table, cols, vals)
}
