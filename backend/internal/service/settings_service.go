package service

import (
	"context"
	"fmt"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/repository"
)

// SettingsService defines the business-logic contract for platform settings.
type SettingsService interface {
	GetSettings(ctx context.Context) (*model.Settings, error)
	UpdateSettings(ctx context.Context, req model.SettingsUpdate) (*model.Settings, error)
}

type settingsService struct {
	settRepo repository.SettingsRepository
}

func NewSettingsService(settRepo repository.SettingsRepository) SettingsService {
	return &settingsService{settRepo: settRepo}
}

func (s *settingsService) GetSettings(ctx context.Context) (*model.Settings, error) {
	return s.settRepo.Get(ctx)
}

func (s *settingsService) UpdateSettings(ctx context.Context, req model.SettingsUpdate) (*model.Settings, error) {
	if req.WarnTempThreshold >= req.CritTempThreshold {
		return nil, fmt.Errorf("%w: warnTempThreshold must be less than critTempThreshold", ErrValidation)
	}

	settings := &model.Settings{
		PollIntervalSecs:    req.PollIntervalSecs,
		CritTempThreshold:   req.CritTempThreshold,
		WarnTempThreshold:   req.WarnTempThreshold,
		AlertEmail:          req.AlertEmail,
		CritAlertsEnabled:   req.CritAlertsEnabled,
		WarnAlertsEnabled:   req.WarnAlertsEnabled,
		AutoProvision:       req.AutoProvision,
		FwChannel:           req.FwChannel,
		LogRetentionDays:    req.LogRetentionDays,
		TelegramEnabled:     req.TelegramEnabled,
		TelegramBotToken:    req.TelegramBotToken,
		TelegramChatID:      req.TelegramChatID,
		TelegramCritEnabled: req.TelegramCritEnabled,
		TelegramWarnEnabled: req.TelegramWarnEnabled,
	}

	if err := s.settRepo.Update(ctx, settings); err != nil {
		return nil, fmt.Errorf("settings service UpdateSettings: %w", err)
	}
	return settings, nil
}
