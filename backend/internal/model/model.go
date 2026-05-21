package model

import "time"

// ── User Role ─────────────────────────────────────────────────────────────────

type UserRole string

const (
	UserRoleAdmin UserRole = "admin"
	UserRoleUser  UserRole = "user"
)

// ── Enums ────────────────────────────────────────────────────────────────────

type RackStatus string

const (
	RackStatusNominal  RackStatus = "Nominal"
	RackStatusWarning  RackStatus = "Warning"
	RackStatusCritical RackStatus = "Critical"
	RackStatusOffline  RackStatus = "Offline"
)

type AlertSeverity string

const (
	AlertSeverityCritical AlertSeverity = "critical"
	AlertSeverityWarning  AlertSeverity = "warning"
	AlertSeverityInfo     AlertSeverity = "info"
)

type LogLevel string

const (
	LogLevelError   LogLevel = "error"
	LogLevelWarning LogLevel = "warning"
	LogLevelInfo    LogLevel = "info"
	LogLevelSuccess LogLevel = "success"
)

type FanState string

const (
	FanStateNormal FanState = "NORMAL"
	FanStateWarm   FanState = "WARM"
	FanStateHigh   FanState = "HIGH"
)

type FirmwareChannel string

const (
	FirmwareChannelStable  FirmwareChannel = "stable"
	FirmwareChannelBeta    FirmwareChannel = "beta"
	FirmwareChannelNightly FirmwareChannel = "nightly"
)

// ── Firestore Models ──────────────────────────────────────────────────────────
// All structs use `firestore:"..."` tags for Firestore serialisation and
// `json:"..."` tags for the HTTP API responses.

// User represents a platform user account.
// Collection: users/{userId}
type User struct {
	ID           string    `firestore:"-"              json:"id"`
	Username     string    `firestore:"username"       json:"username"`
	Email        string    `firestore:"email"          json:"email"`
	PasswordHash string    `firestore:"passwordHash"   json:"-"`
	Role         UserRole  `firestore:"role"           json:"role"`
	CreatedAt    time.Time `firestore:"createdAt"      json:"createdAt"`
	UpdatedAt    time.Time `firestore:"updatedAt"      json:"updatedAt"`
}

// Rack represents a registered server rack.
// Collection: racks/{rackId}
type Rack struct {
	ID           string     `firestore:"-"              json:"id"`
	Name         string     `firestore:"name"           json:"name"`
	Model        string     `firestore:"model"          json:"model"`
	Zone         string     `firestore:"zone"           json:"zone"`
	Units        int        `firestore:"units"          json:"units"`
	Status       RackStatus `firestore:"status"         json:"status"`
	Temp         float64    `firestore:"temp"           json:"temp"`
	MaxTemp      float64    `firestore:"maxTemp"        json:"maxTemp"`
	Humidity     float64    `firestore:"humidity"       json:"humidity"`
	Servers      int        `firestore:"servers"        json:"servers"`
	Sensors      int        `firestore:"sensors"        json:"sensors"`
	APIKeyHash   string     `firestore:"apiKeyHash"     json:"-"`
	APIKeyPrefix string     `firestore:"apiKeyPrefix"   json:"apiKeyPrefix"`
	ImageURL     string     `firestore:"imageUrl"       json:"imageUrl,omitempty"`
	CreatedAt    time.Time  `firestore:"createdAt"      json:"createdAt"`
}

// Telemetry stores a single sensor reading.
// Collection: racks/{rackId}/telemetry/{telemetryId}
type Telemetry struct {
	ID          string    `firestore:"-"              json:"-"`
	RackID      string    `firestore:"rackId"         json:"rackId"`
	Timestamp   time.Time `firestore:"timestamp"      json:"timestamp"`
	Temperature float64   `firestore:"temperature"    json:"temperature"`
	Humidity    float64   `firestore:"humidity"       json:"humidity"`
	Airflow     float64   `firestore:"airflow"        json:"airflow"`
	SensorID    string    `firestore:"sensorId"       json:"sensorId,omitempty"`
}

// Alert represents a temperature alert event.
// Collection: alerts/{alertId}
type Alert struct {
	ID         string        `firestore:"-"              json:"id"`
	Severity   AlertSeverity `firestore:"severity"       json:"severity"`
	Title      string        `firestore:"title"          json:"title"`
	RackID     string        `firestore:"rackId"         json:"rackId"`
	RackLabel  string        `firestore:"rackLabel"      json:"rackLabel"`
	Temp       float64       `firestore:"temp"           json:"temp,omitempty"`
	Resolved   bool          `firestore:"resolved"       json:"resolved"`
	CreatedAt  time.Time     `firestore:"createdAt"      json:"createdAt"`
	ResolvedAt *time.Time    `firestore:"resolvedAt"     json:"resolvedAt"`
}

// LogEntry represents a system event log entry.
// Collection: logs/{logId}
type LogEntry struct {
	ID        string    `firestore:"-"              json:"id"`
	Timestamp time.Time `firestore:"timestamp"      json:"timestamp"`
	Level     LogLevel  `firestore:"level"          json:"level"`
	Rack      string    `firestore:"rack"           json:"rack"`
	Event     string    `firestore:"event"          json:"event"`
	Detail    string    `firestore:"detail"         json:"detail"`
	Temp      *float64  `firestore:"temp"           json:"temp"`
}

// Settings stores platform-wide configuration.
// Document: settings/platform
type Settings struct {
	PollIntervalSecs    int             `firestore:"pollIntervalSecs"    json:"pollIntervalSecs"`
	CritTempThreshold   float64         `firestore:"critTempThreshold"   json:"critTempThreshold"`
	WarnTempThreshold   float64         `firestore:"warnTempThreshold"   json:"warnTempThreshold"`
	AlertEmail          string          `firestore:"alertEmail"          json:"alertEmail"`
	CritAlertsEnabled   bool            `firestore:"critAlertsEnabled"   json:"critAlertsEnabled"`
	WarnAlertsEnabled   bool            `firestore:"warnAlertsEnabled"   json:"warnAlertsEnabled"`
	AutoProvision       bool            `firestore:"autoProvision"       json:"autoProvision"`
	FwChannel           FirmwareChannel `firestore:"fwChannel"           json:"fwChannel"`
	LogRetentionDays    int             `firestore:"logRetentionDays"    json:"logRetentionDays"`
	TelegramEnabled     bool            `firestore:"telegramEnabled"     json:"telegramEnabled"`
	TelegramBotToken    string          `firestore:"telegramBotToken"    json:"telegramBotToken"`
	TelegramChatID      string          `firestore:"telegramChatId"      json:"telegramChatId"`
	TelegramCritEnabled bool            `firestore:"telegramCritEnabled" json:"telegramCritEnabled"`
	TelegramWarnEnabled bool            `firestore:"telegramWarnEnabled" json:"telegramWarnEnabled"`
}

// ── Request / Response DTOs ───────────────────────────────────────────────────

type ProvisionRackRequest struct {
	Name     string `json:"name"     binding:"required,min=1,max=80"`
	Model    string `json:"model"    binding:"required"`
	Zone     string `json:"zone"     binding:"required"`
	Sensors  int    `json:"sensors"  binding:"required,min=1,max=32"`
	ImageURL string `json:"imageUrl"`
}

type ProvisionRackResponse struct {
	Rack   Rack   `json:"rack"`
	APIKey string `json:"apiKey"`
}

type ApiKeyResponse struct {
	RackID    string    `json:"rackId"`
	APIKey    string    `json:"apiKey"`
	CreatedAt time.Time `json:"createdAt"`
}

type TelemetryIngestRequest struct {
	Temperature float64 `json:"temperature" binding:"required"`
	Humidity    float64 `json:"humidity"    binding:"required"`
	Airflow     float64 `json:"airflow"`
	SensorID    string  `json:"sensorId"`
}

type TelemetryPoint struct {
	Timestamp   time.Time `json:"timestamp"`
	Temperature float64   `json:"temperature"`
	Humidity    float64   `json:"humidity"`
	Airflow     float64   `json:"airflow"`
}

type TelemetrySeries struct {
	RackID string           `json:"rackId"`
	Points []TelemetryPoint `json:"points"`
}

// TelemetryLatest is the most recent reading for a rack, enriched with fan state.
type TelemetryLatest struct {
	RackID      string    `json:"rackId"`
	RackName    string    `json:"rackName"`
	Zone        string    `json:"zone"`
	Timestamp   time.Time `json:"timestamp"`
	Temperature float64   `json:"temperature"`
	Humidity    float64   `json:"humidity"`
	Airflow     float64   `json:"airflow"`
	SensorID    string    `json:"sensorId,omitempty"`
	FanState    string    `json:"fanState"`
	Status      string    `json:"status"`
}

type DashboardStats struct {
	TotalRacks          int     `json:"totalRacks"`
	RacksOnline         int     `json:"racksOnline"`
	AvgTemp             float64 `json:"avgTemp"`
	ActiveTempAlerts    int     `json:"activeTempAlerts"`
	CriticalAlerts      int     `json:"criticalAlerts"`
	WarningAlerts       int     `json:"warningAlerts"`
	UptimePct           float64 `json:"uptimePct"`
	ProvisionedThisWeek int     `json:"provisionedThisWeek"`
}

type LogPage struct {
	Entries    []LogEntry `json:"entries"`
	Total      int64      `json:"total"`
	NextCursor *time.Time `json:"nextCursor"`
}

type SettingsUpdate struct {
	PollIntervalSecs    int             `json:"pollIntervalSecs"    binding:"required,oneof=2 5 10 30"`
	CritTempThreshold   float64         `json:"critTempThreshold"   binding:"required"`
	WarnTempThreshold   float64         `json:"warnTempThreshold"   binding:"required"`
	AlertEmail          string          `json:"alertEmail"          binding:"required,email"`
	CritAlertsEnabled   bool            `json:"critAlertsEnabled"`
	WarnAlertsEnabled   bool            `json:"warnAlertsEnabled"`
	AutoProvision       bool            `json:"autoProvision"`
	FwChannel           FirmwareChannel `json:"fwChannel"           binding:"required,oneof=stable beta nightly"`
	LogRetentionDays    int             `json:"logRetentionDays"    binding:"required,oneof=7 14 30 90"`
	TelegramEnabled     bool            `json:"telegramEnabled"`
	TelegramBotToken    string          `json:"telegramBotToken"`
	TelegramChatID      string          `json:"telegramChatId"`
	TelegramCritEnabled bool            `json:"telegramCritEnabled"`
	TelegramWarnEnabled bool            `json:"telegramWarnEnabled"`
}

// ── Auth DTOs ─────────────────────────────────────────────────────────────────

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=30,alphanum"`
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type CreateUserRequest struct {
	Username string   `json:"username" binding:"required,min=3,max=30,alphanum"`
	Email    string   `json:"email"    binding:"required,email"`
	Password string   `json:"password" binding:"required,min=8,max=72"`
	Role     UserRole `json:"role"     binding:"required,oneof=admin user"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword"     binding:"required,min=8,max=72"`
}

type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"`
	Password   string `json:"password"   binding:"required"`
}

type AuthResponse struct {
	Token string     `json:"token"`
	User  UserPublic `json:"user"`
}

type UserPublic struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      UserRole  `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}

type JWTClaims struct {
	UserID   string   `json:"userId"`
	Username string   `json:"username"`
	Role     UserRole `json:"role"`
}

// ── Error responses ───────────────────────────────────────────────────────────

type NotFoundError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type UnauthorizedError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type ValidationIssue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

type ValidationError struct {
	Error  string            `json:"error"`
	Issues []ValidationIssue `json:"issues"`
}

type HealthStatus struct {
	Status string `json:"status"`
}
