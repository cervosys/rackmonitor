package repository

import (
	"context"
	"fmt"

	"racktempmonitor/internal/model"

	"cloud.google.com/go/firestore"
)

const colAlerts = "alerts"

// AlertRepository defines the data-access contract for alerts.
type AlertRepository interface {
	FindAll(ctx context.Context, severity, rackID string, resolved bool) ([]model.Alert, error)
	FindByID(ctx context.Context, id string) (*model.Alert, error)
	Create(ctx context.Context, alert *model.Alert) error
	Update(ctx context.Context, alert *model.Alert) error
	CountActive(ctx context.Context) (int64, error)
	CountActiveBySeverity(ctx context.Context, severity model.AlertSeverity) (int64, error)
}

type alertRepository struct {
	fs *firestore.Client
}

func NewAlertRepository(fs *firestore.Client) AlertRepository {
	return &alertRepository{fs: fs}
}

func (r *alertRepository) FindAll(ctx context.Context, severity, rackID string, resolved bool) ([]model.Alert, error) {
	query := r.fs.Collection(colAlerts).
		Where("resolved", "==", resolved).
		OrderBy("createdAt", firestore.Desc)

	if severity != "" {
		query = query.Where("severity", "==", severity)
	}
	if rackID != "" {
		query = query.Where("rackId", "==", rackID)
	}

	docs, err := query.Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("alert repo FindAll: %w", err)
	}

	alerts := make([]model.Alert, 0, len(docs))
	for _, doc := range docs {
		a, err := docToAlert(doc)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, *a)
	}
	return alerts, nil
}

func (r *alertRepository) FindByID(ctx context.Context, id string) (*model.Alert, error) {
	doc, err := r.fs.Collection(colAlerts).Doc(id).Get(ctx)
	if err != nil {
		return nil, ErrNotFound
	}
	return docToAlert(doc)
}

func (r *alertRepository) Create(ctx context.Context, alert *model.Alert) error {
	_, err := r.fs.Collection(colAlerts).Doc(alert.ID).Set(ctx, alert)
	if err != nil {
		return fmt.Errorf("alert repo Create: %w", err)
	}
	return nil
}

func (r *alertRepository) Update(ctx context.Context, alert *model.Alert) error {
	_, err := r.fs.Collection(colAlerts).Doc(alert.ID).Set(ctx, alert)
	if err != nil {
		return fmt.Errorf("alert repo Update: %w", err)
	}
	return nil
}

func (r *alertRepository) CountActive(ctx context.Context) (int64, error) {
	docs, err := r.fs.Collection(colAlerts).
		Where("resolved", "==", false).
		Documents(ctx).GetAll()
	if err != nil {
		return 0, fmt.Errorf("alert repo CountActive: %w", err)
	}
	return int64(len(docs)), nil
}

func (r *alertRepository) CountActiveBySeverity(ctx context.Context, severity model.AlertSeverity) (int64, error) {
	docs, err := r.fs.Collection(colAlerts).
		Where("resolved", "==", false).
		Where("severity", "==", string(severity)).
		Documents(ctx).GetAll()
	if err != nil {
		return 0, fmt.Errorf("alert repo CountActiveBySeverity: %w", err)
	}
	return int64(len(docs)), nil
}

func docToAlert(doc *firestore.DocumentSnapshot) (*model.Alert, error) {
	var a model.Alert
	if err := doc.DataTo(&a); err != nil {
		return nil, fmt.Errorf("alert repo docToAlert: %w", err)
	}
	a.ID = doc.Ref.ID
	return &a, nil
}
