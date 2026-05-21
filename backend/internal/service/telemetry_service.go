package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/repository"

	"github.com/google/uuid"
)

// TelemetryService defines the business-logic contract for telemetry.
type TelemetryService interface {
	IngestTelemetry(ctx context.Context, rackID string, req model.TelemetryIngestRequest) error
	GetTelemetry(ctx context.Context, rackID string, windowSecs, limit int) (*model.TelemetrySeries, error)
	GetLatestAll(ctx context.Context) ([]model.TelemetryLatest, error)
}

type telemetryService struct {
	rackRepo  repository.RackRepository
	telRepo   repository.TelemetryRepository
	alertRepo repository.AlertRepository
	logRepo   repository.LogRepository
	settRepo  repository.SettingsRepository
}

func NewTelemetryService(
	rackRepo repository.RackRepository,
	telRepo repository.TelemetryRepository,
	alertRepo repository.AlertRepository,
	logRepo repository.LogRepository,
	settRepo repository.SettingsRepository,
) TelemetryService {
	return &telemetryService{
		rackRepo:  rackRepo,
		telRepo:   telRepo,
		alertRepo: alertRepo,
		logRepo:   logRepo,
		settRepo:  settRepo,
	}
}

// EvaluateFanState returns the fan state based on the fan threshold rules.
//
//	temp < 28      → NORMAL
//	28 ≤ temp < 35 → WARM
//	temp ≥ 35      → HIGH
func EvaluateFanState(temp float64) model.FanState {
	switch {
	case temp >= 35:
		return model.FanStateHigh
	case temp >= 28:
		return model.FanStateWarm
	default:
		return model.FanStateNormal
	}
}

func deriveRackStatus(temp, warnThreshold, critThreshold float64) model.RackStatus {
	switch {
	case temp >= critThreshold:
		return model.RackStatusCritical
	case temp >= warnThreshold:
		return model.RackStatusWarning
	default:
		return model.RackStatusNominal
	}
}

func (s *telemetryService) IngestTelemetry(ctx context.Context, rackID string, req model.TelemetryIngestRequest) error {
	rack, err := s.rackRepo.FindByID(ctx, rackID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("telemetry service IngestTelemetry find rack: %w", err)
	}

	point := &model.Telemetry{
		RackID:      rackID,
		Timestamp:   time.Now().UTC(),
		Temperature: req.Temperature,
		Humidity:    req.Humidity,
		Airflow:     req.Airflow,
		SensorID:    req.SensorID,
	}
	if err := s.telRepo.Create(ctx, point); err != nil {
		return fmt.Errorf("telemetry service IngestTelemetry create: %w", err)
	}

	settings, err := s.settRepo.Get(ctx)
	if err != nil {
		settings = &model.Settings{CritTempThreshold: 40.0, WarnTempThreshold: 33.0}
	}

	rack.Temp = req.Temperature
	rack.Humidity = req.Humidity
	rack.Status = deriveRackStatus(req.Temperature, settings.WarnTempThreshold, settings.CritTempThreshold)
	if err := s.rackRepo.Update(ctx, rack); err != nil {
		return fmt.Errorf("telemetry service IngestTelemetry update rack: %w", err)
	}

	fanState := EvaluateFanState(req.Temperature)
	s.emitThermalLog(ctx, rack, req.Temperature, fanState)
	s.evaluateAlerts(ctx, rack, req.Temperature, settings)

	return nil
}

func (s *telemetryService) GetTelemetry(ctx context.Context, rackID string, windowSecs, limit int) (*model.TelemetrySeries, error) {
	if _, err := s.rackRepo.FindByID(ctx, rackID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	since := time.Now().UTC().Add(-time.Duration(windowSecs) * time.Second)
	rows, err := s.telRepo.FindByRack(ctx, rackID, since, limit)
	if err != nil {
		return nil, err
	}

	points := make([]model.TelemetryPoint, len(rows))
	for i, r := range rows {
		points[i] = model.TelemetryPoint{
			Timestamp:   r.Timestamp,
			Temperature: r.Temperature,
			Humidity:    r.Humidity,
			Airflow:     r.Airflow,
		}
	}
	return &model.TelemetrySeries{RackID: rackID, Points: points}, nil
}

// GetLatestAll returns the most recent telemetry reading for every rack.
func (s *telemetryService) GetLatestAll(ctx context.Context) ([]model.TelemetryLatest, error) {
	racks, err := s.rackRepo.FindAll(ctx, "", "")
	if err != nil {
		return nil, fmt.Errorf("telemetry service GetLatestAll racks: %w", err)
	}

	result := make([]model.TelemetryLatest, 0, len(racks))
	since := time.Now().UTC().Add(-24 * time.Hour)

	for _, rack := range racks {
		rows, err := s.telRepo.FindByRack(ctx, rack.ID, since, 1)
		if err != nil || len(rows) == 0 {
			result = append(result, model.TelemetryLatest{
				RackID:   rack.ID,
				RackName: rack.Name,
				Zone:     rack.Zone,
				Status:   string(rack.Status),
				FanState: string(model.FanStateNormal),
			})
			continue
		}
		latest := rows[len(rows)-1]
		result = append(result, model.TelemetryLatest{
			RackID:      rack.ID,
			RackName:    rack.Name,
			Zone:        rack.Zone,
			Timestamp:   latest.Timestamp,
			Temperature: latest.Temperature,
			Humidity:    latest.Humidity,
			Airflow:     latest.Airflow,
			SensorID:    latest.SensorID,
			FanState:    string(EvaluateFanState(latest.Temperature)),
			Status:      string(rack.Status),
		})
	}
	return result, nil
}

func (s *telemetryService) emitThermalLog(ctx context.Context, rack *model.Rack, temp float64, fan model.FanState) {
	var level model.LogLevel
	var event, detail string

	switch fan {
	case model.FanStateHigh:
		level = model.LogLevelError
		event = "THERMAL_CRITICAL"
		detail = fmt.Sprintf("Temperature %.1f°C — fan at full speed (HIGH)", temp)
	case model.FanStateWarm:
		level = model.LogLevelWarning
		event = "THERMAL_WARM"
		detail = fmt.Sprintf("Temperature %.1f°C — fan spinning slowly (WARM)", temp)
	default:
		level = model.LogLevelSuccess
		event = "THERMAL_NORMAL"
		detail = fmt.Sprintf("Temperature %.1f°C — fan stationary (NORMAL)", temp)
	}

	entry := &model.LogEntry{
		ID:        "log_" + uuid.New().String(),
		Timestamp: time.Now().UTC(),
		Level:     level,
		Rack:      rack.ID,
		Event:     event,
		Detail:    detail,
		Temp:      &temp,
	}
	_ = s.logRepo.Create(ctx, entry)
}

func (s *telemetryService) evaluateAlerts(ctx context.Context, rack *model.Rack, temp float64, settings *model.Settings) {
	var severity model.AlertSeverity
	var title string

	switch {
	case temp >= settings.CritTempThreshold:
		severity = model.AlertSeverityCritical
		title = fmt.Sprintf("Temperature critical: %.0f°C", temp)
	case temp >= settings.WarnTempThreshold:
		severity = model.AlertSeverityWarning
		title = fmt.Sprintf("Temperature warning: %.0f°C", temp)
	default:
		return
	}

	alert := &model.Alert{
		ID:        "alert_" + uuid.New().String(),
		Severity:  severity,
		Title:     title,
		RackID:    rack.ID,
		RackLabel: fmt.Sprintf("%s · %s", rack.ID, rack.Zone),
		Temp:      temp,
		Resolved:  false,
		CreatedAt: time.Now().UTC(),
	}
	_ = s.alertRepo.Create(ctx, alert)

	sendTelegramAlert(settings, rack, severity, title, temp)
}

func sendTelegramAlert(settings *model.Settings, rack *model.Rack, severity model.AlertSeverity, title string, temp float64) {
	if !settings.TelegramEnabled {
		return
	}
	if settings.TelegramBotToken == "" || settings.TelegramChatID == "" {
		return
	}
	if severity == model.AlertSeverityCritical && !settings.TelegramCritEnabled {
		return
	}
	if severity == model.AlertSeverityWarning && !settings.TelegramWarnEnabled {
		return
	}

	emoji := "⚠️"
	if severity == model.AlertSeverityCritical {
		emoji = "🔴"
	}

	msg := fmt.Sprintf(
		"%s *RackTempMonitor Alert*\n\n"+
			"*Rack:* `%s` — %s\n"+
			"*Zone:* %s\n"+
			"*Temp:* `%.1f°C`\n"+
			"*Status:* %s\n"+
			"*Time:* %s",
		emoji,
		rack.ID, rack.Name,
		rack.Zone,
		temp,
		title,
		time.Now().UTC().Format("2006-01-02 15:04:05 UTC"),
	)

	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", settings.TelegramBotToken)
	params := url.Values{}
	params.Set("chat_id", settings.TelegramChatID)
	params.Set("text", msg)
	params.Set("parse_mode", "Markdown")

	resp, err := http.PostForm(apiURL, params)
	if err != nil {
		log.Printf("telegram: send failed: %v", err)
		return
	}
	defer resp.Body.Close()

	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	if resp.StatusCode != http.StatusOK {
		log.Printf("telegram: non-200 response %d: %s", resp.StatusCode, buf.String())
	}
}
