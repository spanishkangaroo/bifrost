package adminstore

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// AdminProviderConnection stores the connection details for an external admin provider.
type AdminProviderConnection struct {
	ID             string `gorm:"primaryKey;type:varchar(255)" json:"id"`
	Provider       string `gorm:"not null;index" json:"provider"`
	Name           string `gorm:"not null" json:"name"`
	APIKeyEncrypted string `gorm:"column:api_key_encrypted;not null" json:"-"`
	Status         string `gorm:"not null;default:active" json:"status"`
	LastError      string `gorm:"type:text" json:"last_error,omitempty"`
	Metadata       string `gorm:"type:text" json:"-"`
	CreatedAt      time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt      time.Time `gorm:"not null" json:"updated_at"`

	ParsedMetadata map[string]any `gorm:"-" json:"metadata,omitempty"`
}

func (AdminProviderConnection) TableName() string { return "admin_provider_connections" }

func (m *AdminProviderConnection) BeforeSave(_ *gorm.DB) error {
	if m.ParsedMetadata != nil {
		data, err := json.Marshal(m.ParsedMetadata)
		if err != nil {
			return err
		}
		s := string(data)
		m.Metadata = s
	} else {
		m.Metadata = ""
	}
	return nil
}

func (m *AdminProviderConnection) AfterFind(_ *gorm.DB) error {
	if m.Metadata != "" {
		return json.Unmarshal([]byte(m.Metadata), &m.ParsedMetadata)
	}
	return nil
}

// AdminProviderUser stores user data synced from an external provider.
type AdminProviderUser struct {
	ID           string `gorm:"primaryKey" json:"id"`
	ConnectionID string `gorm:"not null;index" json:"connection_id"`
	ExternalID   string `gorm:"not null" json:"external_id"`
	Email        string `gorm:"not null;index" json:"email"`
	Name         string `json:"name,omitempty"`
	Role         string `gorm:"not null" json:"role"`
	Status       string `gorm:"not null;default:active" json:"status"`
	RawData      string `gorm:"type:text" json:"-"`
	LastSyncedAt time.Time `gorm:"not null" json:"last_synced_at"`
	CreatedAt    time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt    time.Time `gorm:"not null" json:"updated_at"`

	ParsedRawData map[string]any `gorm:"-" json:"raw_data,omitempty"`
}

func (AdminProviderUser) TableName() string { return "admin_provider_users" }

func (m *AdminProviderUser) BeforeSave(_ *gorm.DB) error {
	if m.ParsedRawData != nil {
		data, err := json.Marshal(m.ParsedRawData)
		if err != nil {
			return err
		}
		s := string(data)
		m.RawData = s
	} else {
		m.RawData = ""
	}
	return nil
}

func (m *AdminProviderUser) AfterFind(_ *gorm.DB) error {
	if m.RawData != "" {
		return json.Unmarshal([]byte(m.RawData), &m.ParsedRawData)
	}
	return nil
}

// AdminProviderLicense stores license data synced from an external provider.
type AdminProviderLicense struct {
	ID           string `gorm:"primaryKey" json:"id"`
	ConnectionID string `gorm:"not null;index" json:"connection_id"`
	UserID       string `gorm:"not null;index" json:"user_id"`
	LicenseType  string `gorm:"not null" json:"license_type"`
	ExternalID   string `json:"external_id,omitempty"`
	Name         string `json:"name,omitempty"`
	Status       string `gorm:"not null;default:active" json:"status"`
	Metadata     string `gorm:"type:text" json:"-"`
	CreatedAt    time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt    time.Time `gorm:"not null" json:"updated_at"`

	ParsedMetadata map[string]any `gorm:"-" json:"metadata,omitempty"`
}

func (AdminProviderLicense) TableName() string { return "admin_provider_licenses" }

func (m *AdminProviderLicense) BeforeSave(_ *gorm.DB) error {
	if m.ParsedMetadata != nil {
		data, err := json.Marshal(m.ParsedMetadata)
		if err != nil {
			return err
		}
		s := string(data)
		m.Metadata = s
	} else {
		m.Metadata = ""
	}
	return nil
}

func (m *AdminProviderLicense) AfterFind(_ *gorm.DB) error {
	if m.Metadata != "" {
		return json.Unmarshal([]byte(m.Metadata), &m.ParsedMetadata)
	}
	return nil
}

// AdminAuditLogEntry stores an immutable audit log entry for admin actions.
type AdminAuditLogEntry struct {
	ID           string `gorm:"primaryKey" json:"id"`
	ConnectionID string `gorm:"not null;index" json:"connection_id"`
	Actor        string `gorm:"not null" json:"actor"`
	Action       string `gorm:"not null" json:"action"`
	TargetType   string `gorm:"not null" json:"target_type"`
	TargetID     string `gorm:"not null" json:"target_id"`
	Status       string `gorm:"not null" json:"status"`
	Diff         string `gorm:"type:text" json:"-"`
	Error        string `gorm:"type:text" json:"error,omitempty"`
	CreatedAt    time.Time `gorm:"autoCreateTime;not null" json:"created_at"`

	ParsedDiff map[string]any `gorm:"-" json:"diff,omitempty"`
}

func (AdminAuditLogEntry) TableName() string { return "admin_audit_log_entries" }

func (m *AdminAuditLogEntry) BeforeSave(_ *gorm.DB) error {
	if m.ParsedDiff != nil {
		data, err := json.Marshal(m.ParsedDiff)
		if err != nil {
			return err
		}
		s := string(data)
		m.Diff = s
	} else {
		m.Diff = ""
	}
	return nil
}

func (m *AdminAuditLogEntry) AfterFind(_ *gorm.DB) error {
	if m.Diff != "" {
		return json.Unmarshal([]byte(m.Diff), &m.ParsedDiff)
	}
	return nil
}

// AdminSyncState tracks the sync status for a provider connection.
type AdminSyncState struct {
	ConnectionID       string    `gorm:"primaryKey" json:"connection_id"`
	LastFullSync       time.Time `json:"last_full_sync,omitempty"`
	LastIncrementalSync time.Time `json:"last_incremental_sync,omitempty"`
	SyncStatus         string    `gorm:"not null;default:idle" json:"sync_status"`
	UsersSynced        int       `gorm:"default:0" json:"users_synced"`
	LicensesSynced     int       `gorm:"default:0" json:"licenses_synced"`
	Error              string    `gorm:"type:text" json:"error,omitempty"`
	UpdatedAt          time.Time `gorm:"not null" json:"updated_at"`
}

func (AdminSyncState) TableName() string { return "admin_sync_states" }
