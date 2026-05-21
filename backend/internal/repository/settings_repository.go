package repository

import (
	"context"
	"fmt"

	"racktempmonitor/internal/model"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	colSettings     = "settings"
	docSettingsID   = "platform"
)

// SettingsRepository defines the data-access contract for platform settings.
type SettingsRepository interface {
	Get(ctx context.Context) (*model.Settings, error)
	Update(ctx context.Context, s *model.Settings) error
}

type settingsRepository struct {
	fs *firestore.Client
}

func NewSettingsRepository(fs *firestore.Client) SettingsRepository {
	return &settingsRepository{fs: fs}
}

func (r *settingsRepository) Get(ctx context.Context) (*model.Settings, error) {
	doc, err := r.fs.Collection(colSettings).Doc(docSettingsID).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			// Return sensible defaults if the document doesn't exist yet.
			return defaultSettings(), nil
		}
		return nil, fmt.Errorf("settings repo Get: %w", err)
	}

	var s model.Settings
	if err := doc.DataTo(&s); err != nil {
		return nil, fmt.Errorf("settings repo docTo: %w", err)
	}
	return &s, nil
}

func (r *settingsRepository) Update(ctx context.Context, s *model.Settings) error {
	_, err := r.fs.Collection(colSettings).Doc(docSettingsID).Set(ctx, s)
	if err != nil {
		return fmt.Errorf("settings repo Update: %w", err)
	}
	return nil
}

func defaultSettings() *model.Settings {
	return &model.Settings{
		PollIntervalSecs:  5,
		CritTempThreshold: 40.0,
		WarnTempThreshold: 33.0,
		AlertEmail:        "admin@racktempmonitor.io",
		CritAlertsEnabled: true,
		WarnAlertsEnabled: true,
		AutoProvision:     false,
		FwChannel:         model.FirmwareChannelStable,
		LogRetentionDays:  30,
	}
}
