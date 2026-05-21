package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/repository"
)

// AlertService defines the business-logic contract for alerts.
type AlertService interface {
	ListAlerts(ctx context.Context, severity, rackID string, resolved bool) ([]model.Alert, error)
	ResolveAlert(ctx context.Context, alertID string) (*model.Alert, error)
}

type alertService struct {
	alertRepo repository.AlertRepository
}

func NewAlertService(alertRepo repository.AlertRepository) AlertService {
	return &alertService{alertRepo: alertRepo}
}

func (s *alertService) ListAlerts(ctx context.Context, severity, rackID string, resolved bool) ([]model.Alert, error) {
	return s.alertRepo.FindAll(ctx, severity, rackID, resolved)
}

func (s *alertService) ResolveAlert(ctx context.Context, alertID string) (*model.Alert, error) {
	alert, err := s.alertRepo.FindByID(ctx, alertID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("alert service ResolveAlert find: %w", err)
	}

	now := time.Now().UTC()
	alert.Resolved = true
	alert.ResolvedAt = &now

	if err := s.alertRepo.Update(ctx, alert); err != nil {
		return nil, fmt.Errorf("alert service ResolveAlert update: %w", err)
	}
	return alert, nil
}
