package service

import (
	"context"
	"time"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/repository"
)

// LogService defines the business-logic contract for system logs.
type LogService interface {
	ListLogs(ctx context.Context, level, rackID string, limit int, before *time.Time) (*model.LogPage, error)
}

type logService struct {
	logRepo repository.LogRepository
}

func NewLogService(logRepo repository.LogRepository) LogService {
	return &logService{logRepo: logRepo}
}

func (s *logService) ListLogs(ctx context.Context, level, rackID string, limit int, before *time.Time) (*model.LogPage, error) {
	entries, total, err := s.logRepo.FindAll(ctx, level, rackID, limit, before)
	if err != nil {
		return nil, err
	}

	page := &model.LogPage{
		Entries: entries,
		Total:   total,
	}

	if int64(len(entries)) < total && len(entries) > 0 {
		cursor := entries[len(entries)-1].Timestamp
		page.NextCursor = &cursor
	}

	return page, nil
}
