package repository

import (
	"context"
	"fmt"
	"time"

	"racktempmonitor/internal/model"

	"cloud.google.com/go/firestore"
)

const colLogs = "logs"

// LogRepository defines the data-access contract for log entries.
type LogRepository interface {
	Create(ctx context.Context, entry *model.LogEntry) error
	FindAll(ctx context.Context, level, rackID string, limit int, before *time.Time) ([]model.LogEntry, int64, error)
	DeleteOlderThan(ctx context.Context, cutoff time.Time) error
}

type logRepository struct {
	fs *firestore.Client
}

func NewLogRepository(fs *firestore.Client) LogRepository {
	return &logRepository{fs: fs}
}

func (r *logRepository) Create(ctx context.Context, entry *model.LogEntry) error {
	_, err := r.fs.Collection(colLogs).Doc(entry.ID).Set(ctx, entry)
	if err != nil {
		return fmt.Errorf("log repo Create: %w", err)
	}
	return nil
}

func (r *logRepository) FindAll(ctx context.Context, level, rackID string, limit int, before *time.Time) ([]model.LogEntry, int64, error) {
	// Build filtered query for total count.
	countQuery := r.fs.Collection(colLogs).Query
	if level != "" {
		countQuery = countQuery.Where("level", "==", level)
	}
	if rackID != "" {
		countQuery = countQuery.Where("rack", "==", rackID)
	}
	if before != nil {
		countQuery = countQuery.Where("timestamp", "<", *before)
	}

	allDocs, err := countQuery.Documents(ctx).GetAll()
	if err != nil {
		return nil, 0, fmt.Errorf("log repo FindAll count: %w", err)
	}
	total := int64(len(allDocs))

	// Paginated query.
	pageQuery := countQuery.OrderBy("timestamp", firestore.Desc).Limit(limit)
	docs, err := pageQuery.Documents(ctx).GetAll()
	if err != nil {
		return nil, 0, fmt.Errorf("log repo FindAll page: %w", err)
	}

	entries := make([]model.LogEntry, 0, len(docs))
	for _, doc := range docs {
		var e model.LogEntry
		if err := doc.DataTo(&e); err != nil {
			return nil, 0, fmt.Errorf("log repo docTo: %w", err)
		}
		e.ID = doc.Ref.ID
		entries = append(entries, e)
	}
	return entries, total, nil
}

func (r *logRepository) DeleteOlderThan(ctx context.Context, cutoff time.Time) error {
	docs, err := r.fs.Collection(colLogs).
		Where("timestamp", "<", cutoff).
		Documents(ctx).GetAll()
	if err != nil {
		return fmt.Errorf("log repo DeleteOlderThan query: %w", err)
	}

	batch := r.fs.Batch()
	for _, doc := range docs {
		batch.Delete(doc.Ref)
	}
	if len(docs) > 0 {
		if _, err := batch.Commit(ctx); err != nil {
			return fmt.Errorf("log repo DeleteOlderThan commit: %w", err)
		}
	}
	return nil
}
