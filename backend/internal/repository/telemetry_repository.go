package repository

import (
	"context"
	"fmt"
	"time"

	"racktempmonitor/internal/model"

	"cloud.google.com/go/firestore"
)

// TelemetryRepository defines the data-access contract for telemetry.
// Telemetry is stored as a subcollection: racks/{rackId}/telemetry/{id}
type TelemetryRepository interface {
	Create(ctx context.Context, t *model.Telemetry) error
	FindByRack(ctx context.Context, rackID string, since time.Time, limit int) ([]model.Telemetry, error)
	DeleteOlderThan(ctx context.Context, rackID string, cutoff time.Time) error
}

type telemetryRepository struct {
	fs *firestore.Client
}

func NewTelemetryRepository(fs *firestore.Client) TelemetryRepository {
	return &telemetryRepository{fs: fs}
}

func (r *telemetryRepository) col(rackID string) *firestore.CollectionRef {
	return r.fs.Collection(colRacks).Doc(rackID).Collection("telemetry")
}

func (r *telemetryRepository) Create(ctx context.Context, t *model.Telemetry) error {
	ref, _, err := r.col(t.RackID).Add(ctx, t)
	if err != nil {
		return fmt.Errorf("telemetry repo Create: %w", err)
	}
	t.ID = ref.ID
	return nil
}

func (r *telemetryRepository) FindByRack(ctx context.Context, rackID string, since time.Time, limit int) ([]model.Telemetry, error) {
	docs, err := r.col(rackID).
		Where("timestamp", ">=", since).
		OrderBy("timestamp", firestore.Asc).
		Limit(limit).
		Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("telemetry repo FindByRack: %w", err)
	}

	rows := make([]model.Telemetry, 0, len(docs))
	for _, doc := range docs {
		var t model.Telemetry
		if err := doc.DataTo(&t); err != nil {
			return nil, fmt.Errorf("telemetry repo docTo: %w", err)
		}
		t.ID = doc.Ref.ID
		rows = append(rows, t)
	}
	return rows, nil
}

func (r *telemetryRepository) DeleteOlderThan(ctx context.Context, rackID string, cutoff time.Time) error {
	docs, err := r.col(rackID).
		Where("timestamp", "<", cutoff).
		Documents(ctx).GetAll()
	if err != nil {
		return fmt.Errorf("telemetry repo DeleteOlderThan query: %w", err)
	}

	batch := r.fs.Batch()
	for _, doc := range docs {
		batch.Delete(doc.Ref)
	}
	if len(docs) > 0 {
		if _, err := batch.Commit(ctx); err != nil {
			return fmt.Errorf("telemetry repo DeleteOlderThan commit: %w", err)
		}
	}
	return nil
}
