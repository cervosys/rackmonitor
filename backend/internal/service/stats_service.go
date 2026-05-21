package service

import (
	"context"
	"time"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/repository"
)

// StatsService defines the business-logic contract for dashboard statistics.
type StatsService interface {
	GetDashboardStats(ctx context.Context) (*model.DashboardStats, error)
}

type statsService struct {
	rackRepo  repository.RackRepository
	alertRepo repository.AlertRepository
}

func NewStatsService(rackRepo repository.RackRepository, alertRepo repository.AlertRepository) StatsService {
	return &statsService{rackRepo: rackRepo, alertRepo: alertRepo}
}

func (s *statsService) GetDashboardStats(ctx context.Context) (*model.DashboardStats, error) {
	racks, err := s.rackRepo.FindAll(ctx, "", "")
	if err != nil {
		return nil, err
	}

	totalRacks := len(racks)
	racksOnline := 0
	tempSum := 0.0
	tempCount := 0
	oneWeekAgo := time.Now().UTC().AddDate(0, 0, -7)
	provisionedThisWeek := 0

	for _, r := range racks {
		if r.Status == model.RackStatusNominal || r.Status == model.RackStatusWarning {
			racksOnline++
			tempSum += r.Temp
			tempCount++
		}
		if r.CreatedAt.After(oneWeekAgo) {
			provisionedThisWeek++
		}
	}

	avgTemp := 0.0
	if tempCount > 0 {
		avgTemp = tempSum / float64(tempCount)
	}

	activeAlerts, _ := s.alertRepo.CountActive(ctx)
	critAlerts, _ := s.alertRepo.CountActiveBySeverity(ctx, model.AlertSeverityCritical)
	warnAlerts, _ := s.alertRepo.CountActiveBySeverity(ctx, model.AlertSeverityWarning)

	uptimePct := 0.0
	if totalRacks > 0 {
		uptimePct = float64(racksOnline) / float64(totalRacks) * 100.0
	}

	return &model.DashboardStats{
		TotalRacks:          totalRacks,
		RacksOnline:         racksOnline,
		AvgTemp:             avgTemp,
		ActiveTempAlerts:    int(activeAlerts),
		CriticalAlerts:      int(critAlerts),
		WarningAlerts:       int(warnAlerts),
		UptimePct:           uptimePct,
		ProvisionedThisWeek: provisionedThisWeek,
	}, nil
}
