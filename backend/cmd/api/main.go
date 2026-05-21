package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"racktempmonitor/internal/database"
	"racktempmonitor/internal/handler"
	"racktempmonitor/internal/model"
	"racktempmonitor/internal/repository"
	"racktempmonitor/internal/service"
	"racktempmonitor/pkg/crypto"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("main: no .env file found, using environment variables")
	}

	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("main: JWT_SECRET environment variable must be set")
	}

	ctx := context.Background()

	fb := database.New(ctx)
	fs := fb.Client
	defer fs.Close()

	userRepo := repository.NewUserRepository(fs)
	rackRepo := repository.NewRackRepository(fs)
	telRepo := repository.NewTelemetryRepository(fs)
	alertRepo := repository.NewAlertRepository(fs)
	logRepo := repository.NewLogRepository(fs)
	settRepo := repository.NewSettingsRepository(fs)

	seedAdmin(ctx, userRepo)
	seedSettings(ctx, settRepo)

	authSvc := service.NewAuthService(userRepo)
	rackSvc := service.NewRackService(rackRepo, logRepo)
	telSvc := service.NewTelemetryService(rackRepo, telRepo, alertRepo, logRepo, settRepo)
	alertSvc := service.NewAlertService(alertRepo)
	logSvc := service.NewLogService(logRepo)
	statsSvc := service.NewStatsService(rackRepo, alertRepo)
	settSvc := service.NewSettingsService(settRepo)

	deps := handler.RouterDeps{
		HealthH:    handler.NewHealthHandler(),
		AuthH:      handler.NewAuthHandler(authSvc),
		RackH:      handler.NewRackHandler(rackSvc),
		TelemetryH: handler.NewTelemetryHandler(telSvc),
		AlertH:     handler.NewAlertHandler(alertSvc),
		LogH:       handler.NewLogHandler(logSvc),
		StatsH:     handler.NewStatsHandler(statsSvc),
		SettingsH:  handler.NewSettingsHandler(settSvc, rackSvc),
		RackRepo:   rackRepo,
	}

	var origins []string
	if originsEnv := os.Getenv("ALLOWED_ORIGINS"); originsEnv != "" {
		for _, o := range strings.Split(originsEnv, ",") {
			if trimmed := strings.TrimSpace(o); trimmed != "" {
				origins = append(origins, trimmed)
			}
		}
	}

	r := handler.NewRouter(deps, origins)

	port := os.Getenv("PORT")
	if port == "" {
		port = "9090"
	}

	log.Printf("main: RackTempMonitor API listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("main: server error: %v", err)
	}
}

func seedAdmin(ctx context.Context, userRepo repository.UserRepository) {
	exists, err := userRepo.ExistsByUsername(ctx, adminUsername())
	if err != nil {
		log.Printf("main: seedAdmin check: %v", err)
		return
	}
	if exists {
		return
	}

	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		password = "Admin@1234"
	}

	hash, err := crypto.HashPassword(password)
	if err != nil {
		log.Fatalf("main: seedAdmin hash: %v", err)
	}

	now := time.Now().UTC()
	admin := &model.User{
		ID:           "user_admin_" + uuid.New().String()[:8],
		Username:     adminUsername(),
		Email:        adminEmail(),
		PasswordHash: hash,
		Role:         model.UserRoleAdmin,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := userRepo.Create(ctx, admin); err != nil {
		log.Printf("main: seedAdmin create: %v", err)
		return
	}
	log.Printf("main: default admin created — username: %s  password: %s", admin.Username, password)
}

func seedSettings(ctx context.Context, settRepo repository.SettingsRepository) {
	s, err := settRepo.Get(ctx)
	if err != nil || s == nil {
		return
	}
	if s.PollIntervalSecs == 0 {
		defaults := &model.Settings{
			PollIntervalSecs:  5,
			CritTempThreshold: 40.0,
			WarnTempThreshold: 33.0,
			AlertEmail:        adminEmail(),
			CritAlertsEnabled: true,
			WarnAlertsEnabled: true,
			AutoProvision:     false,
			FwChannel:         model.FirmwareChannelStable,
			LogRetentionDays:  30,
		}
		if err := settRepo.Update(ctx, defaults); err != nil {
			log.Printf("main: seedSettings: %v", err)
		}
	}
}

func adminUsername() string {
	if v := os.Getenv("ADMIN_USERNAME"); v != "" {
		return v
	}
	return "admin"
}

func adminEmail() string {
	if v := os.Getenv("ADMIN_EMAIL"); v != "" {
		return v
	}
	return "admin@racktempmonitor.io"
}
