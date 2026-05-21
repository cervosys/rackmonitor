package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/repository"
	"racktempmonitor/pkg/crypto"

	"github.com/google/uuid"
)

// RackService defines the business-logic contract for racks.
type RackService interface {
	ListRacks(ctx context.Context, rackStatus, zone string) ([]model.Rack, error)
	GetRack(ctx context.Context, id string) (*model.Rack, error)
	ProvisionRack(ctx context.Context, req model.ProvisionRackRequest) (*model.ProvisionRackResponse, error)
	DeleteRack(ctx context.Context, id string) error
	RotateAPIKey(ctx context.Context, rackID string) (*model.ApiKeyResponse, error)
	RotateAllAPIKeys(ctx context.Context) (map[string]string, error)
}

type rackService struct {
	rackRepo repository.RackRepository
	logRepo  repository.LogRepository
}

func NewRackService(rackRepo repository.RackRepository, logRepo repository.LogRepository) RackService {
	return &rackService{rackRepo: rackRepo, logRepo: logRepo}
}

func (s *rackService) ListRacks(ctx context.Context, rackStatus, zone string) ([]model.Rack, error) {
	return s.rackRepo.FindAll(ctx, rackStatus, zone)
}

func (s *rackService) GetRack(ctx context.Context, id string) (*model.Rack, error) {
	rack, err := s.rackRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return rack, nil
}

func (s *rackService) ProvisionRack(ctx context.Context, req model.ProvisionRackRequest) (*model.ProvisionRackResponse, error) {
	plaintext, hash, err := crypto.GenerateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("rack service ProvisionRack key: %w", err)
	}

	rackID := "RACK-" + uuid.New().String()[:8]
	rack := &model.Rack{
		ID:           rackID,
		Name:         req.Name,
		Model:        req.Model,
		Zone:         req.Zone,
		Units:        42,
		Status:       model.RackStatusOffline,
		Temp:         0,
		MaxTemp:      40.0,
		Humidity:     0,
		Servers:      0,
		Sensors:      req.Sensors,
		APIKeyHash:   hash,
		APIKeyPrefix: crypto.KeyPrefix(plaintext),
		ImageURL:     req.ImageURL,
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.rackRepo.Create(ctx, rack); err != nil {
		return nil, fmt.Errorf("rack service ProvisionRack create: %w", err)
	}

	s.writeLog(ctx, model.LogLevelSuccess, rackID, "RACK_PROVISIONED",
		fmt.Sprintf("Rack %s (%s) provisioned in %s", rack.Name, rack.Model, rack.Zone), nil)

	return &model.ProvisionRackResponse{Rack: *rack, APIKey: plaintext}, nil
}

func (s *rackService) DeleteRack(ctx context.Context, id string) error {
	if _, err := s.GetRack(ctx, id); err != nil {
		return err
	}
	if err := s.rackRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("rack service DeleteRack: %w", err)
	}
	s.writeLog(ctx, model.LogLevelInfo, id, "RACK_DELETED",
		fmt.Sprintf("Rack %s permanently removed", id), nil)
	return nil
}

func (s *rackService) RotateAPIKey(ctx context.Context, rackID string) (*model.ApiKeyResponse, error) {
	rack, err := s.GetRack(ctx, rackID)
	if err != nil {
		return nil, err
	}

	plaintext, hash, err := crypto.GenerateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("rack service RotateAPIKey key: %w", err)
	}

	rack.APIKeyHash = hash
	rack.APIKeyPrefix = crypto.KeyPrefix(plaintext)
	if err := s.rackRepo.Update(ctx, rack); err != nil {
		return nil, fmt.Errorf("rack service RotateAPIKey update: %w", err)
	}

	s.writeLog(ctx, model.LogLevelInfo, rackID, "API_KEY_ROTATED",
		fmt.Sprintf("API key rotated for rack %s", rackID), nil)

	return &model.ApiKeyResponse{
		RackID:    rackID,
		APIKey:    plaintext,
		CreatedAt: time.Now().UTC(),
	}, nil
}

func (s *rackService) RotateAllAPIKeys(ctx context.Context) (map[string]string, error) {
	racks, err := s.rackRepo.FindAll(ctx, "", "")
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(racks))
	for _, rack := range racks {
		plaintext, hash, err := crypto.GenerateAPIKey()
		if err != nil {
			return nil, err
		}
		rack.APIKeyHash = hash
		rack.APIKeyPrefix = crypto.KeyPrefix(plaintext)
		if err := s.rackRepo.Update(ctx, &rack); err != nil {
			return nil, err
		}
		result[rack.ID] = plaintext
	}

	s.writeLog(ctx, model.LogLevelInfo, "SYSTEM", "ALL_KEYS_ROTATED",
		fmt.Sprintf("API keys rotated for %d racks", len(racks)), nil)

	return result, nil
}

func (s *rackService) writeLog(ctx context.Context, level model.LogLevel, rack, event, detail string, temp *float64) {
	entry := &model.LogEntry{
		ID:        "log_" + uuid.New().String(),
		Timestamp: time.Now().UTC(),
		Level:     level,
		Rack:      rack,
		Event:     event,
		Detail:    detail,
		Temp:      temp,
	}
	_ = s.logRepo.Create(ctx, entry)
}
