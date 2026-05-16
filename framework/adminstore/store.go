package adminstore

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AdminStore interface {
	AutoMigrate(ctx context.Context) error

	// ProviderConnection CRUD
	CreateProviderConnection(ctx context.Context, conn *AdminProviderConnection) error
	GetProviderConnection(ctx context.Context, id string) (*AdminProviderConnection, error)
	ListProviderConnections(ctx context.Context) ([]*AdminProviderConnection, error)
	UpdateProviderConnection(ctx context.Context, conn *AdminProviderConnection) error
	DeleteProviderConnection(ctx context.Context, id string) error
	UpdateProviderConnectionStatus(ctx context.Context, id string, status string) error

	// ProviderUser CRUD
	CreateProviderUser(ctx context.Context, user *AdminProviderUser) error
	GetProviderUser(ctx context.Context, id string) (*AdminProviderUser, error)
	GetProviderUserByExternalID(ctx context.Context, connectionID string, externalID string) (*AdminProviderUser, error)
	ListProviderUsersByConnection(ctx context.Context, connectionID string) ([]*AdminProviderUser, error)
	UpdateProviderUser(ctx context.Context, user *AdminProviderUser) error
	DeleteProviderUser(ctx context.Context, id string) error
	UpdateProviderUserStatus(ctx context.Context, id string, status string) error

	// ProviderLicense CRUD
	CreateProviderLicense(ctx context.Context, license *AdminProviderLicense) error
	GetProviderLicense(ctx context.Context, id string) (*AdminProviderLicense, error)
	ListProviderLicensesByUser(ctx context.Context, userID string) ([]*AdminProviderLicense, error)
	ListProviderLicensesByConnection(ctx context.Context, connectionID string) ([]*AdminProviderLicense, error)
	UpdateProviderLicense(ctx context.Context, license *AdminProviderLicense) error
	DeleteProviderLicense(ctx context.Context, id string) error
	UpdateProviderLicenseStatus(ctx context.Context, id string, status string) error

	// AuditLogEntry CRUD
	CreateAuditLogEntry(ctx context.Context, entry *AdminAuditLogEntry) error
	GetAuditLogEntry(ctx context.Context, id string) (*AdminAuditLogEntry, error)
	ListAuditLogEntries(ctx context.Context, page int, pageSize int) ([]*AdminAuditLogEntry, int64, error)
	ListAuditLogEntriesByConnection(ctx context.Context, connectionID string, page int, pageSize int) ([]*AdminAuditLogEntry, int64, error)

	// SyncState
	CreateOrUpdateSyncState(ctx context.Context, state *AdminSyncState) error
	GetSyncStateByConnectionID(ctx context.Context, connectionID string) (*AdminSyncState, error)
}

type RDBAdminStore struct {
	db *gorm.DB
}

func NewRDBAdminStore(db *gorm.DB) *RDBAdminStore {
	return &RDBAdminStore{db: db}
}

func (s *RDBAdminStore) AutoMigrate(ctx context.Context) error {
	return s.db.WithContext(ctx).AutoMigrate(
		&AdminProviderConnection{},
		&AdminProviderUser{},
		&AdminProviderLicense{},
		&AdminAuditLogEntry{},
		&AdminSyncState{},
	)
}

// ProviderConnection CRUD

func (s *RDBAdminStore) CreateProviderConnection(ctx context.Context, conn *AdminProviderConnection) error {
	if conn.ID == "" {
		conn.ID = uuid.New().String()
	}
	conn.CreatedAt = time.Now().UTC()
	conn.UpdatedAt = time.Now().UTC()
	return s.db.WithContext(ctx).Create(conn).Error
}

func (s *RDBAdminStore) GetProviderConnection(ctx context.Context, id string) (*AdminProviderConnection, error) {
	var conn AdminProviderConnection
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&conn).Error; err != nil {
		return nil, err
	}
	return &conn, nil
}

func (s *RDBAdminStore) ListProviderConnections(ctx context.Context) ([]*AdminProviderConnection, error) {
	var conns []*AdminProviderConnection
	err := s.db.WithContext(ctx).Order("created_at DESC").Find(&conns).Error
	return conns, err
}

func (s *RDBAdminStore) UpdateProviderConnection(ctx context.Context, conn *AdminProviderConnection) error {
	conn.UpdatedAt = time.Now().UTC()
	return s.db.WithContext(ctx).Save(conn).Error
}

func (s *RDBAdminStore) DeleteProviderConnection(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&AdminProviderConnection{}, "id = ?", id).Error
}

func (s *RDBAdminStore) UpdateProviderConnectionStatus(ctx context.Context, id string, status string) error {
	return s.db.WithContext(ctx).Model(&AdminProviderConnection{}).Where("id = ?", id).Updates(map[string]any{
		"status":     status,
		"updated_at": time.Now().UTC(),
	}).Error
}

// ProviderUser CRUD

func (s *RDBAdminStore) CreateProviderUser(ctx context.Context, user *AdminProviderUser) error {
	if user.ID == "" {
		user.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	user.LastSyncedAt = now
	user.CreatedAt = now
	user.UpdatedAt = now
	return s.db.WithContext(ctx).Create(user).Error
}

func (s *RDBAdminStore) GetProviderUser(ctx context.Context, id string) (*AdminProviderUser, error) {
	var user AdminProviderUser
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *RDBAdminStore) GetProviderUserByExternalID(ctx context.Context, connectionID string, externalID string) (*AdminProviderUser, error) {
	var user AdminProviderUser
	if err := s.db.WithContext(ctx).Where("connection_id = ? AND external_id = ?", connectionID, externalID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *RDBAdminStore) ListProviderUsersByConnection(ctx context.Context, connectionID string) ([]*AdminProviderUser, error) {
	var users []*AdminProviderUser
	err := s.db.WithContext(ctx).Where("connection_id = ?", connectionID).Order("created_at DESC").Find(&users).Error
	return users, err
}

func (s *RDBAdminStore) UpdateProviderUser(ctx context.Context, user *AdminProviderUser) error {
	user.UpdatedAt = time.Now().UTC()
	return s.db.WithContext(ctx).Save(user).Error
}

func (s *RDBAdminStore) DeleteProviderUser(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&AdminProviderUser{}, "id = ?", id).Error
}

func (s *RDBAdminStore) UpdateProviderUserStatus(ctx context.Context, id string, status string) error {
	return s.db.WithContext(ctx).Model(&AdminProviderUser{}).Where("id = ?", id).Updates(map[string]any{
		"status":     status,
		"updated_at": time.Now().UTC(),
	}).Error
}

// ProviderLicense CRUD

func (s *RDBAdminStore) CreateProviderLicense(ctx context.Context, license *AdminProviderLicense) error {
	if license.ID == "" {
		license.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	license.CreatedAt = now
	license.UpdatedAt = now
	return s.db.WithContext(ctx).Create(license).Error
}

func (s *RDBAdminStore) GetProviderLicense(ctx context.Context, id string) (*AdminProviderLicense, error) {
	var license AdminProviderLicense
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&license).Error; err != nil {
		return nil, err
	}
	return &license, nil
}

func (s *RDBAdminStore) ListProviderLicensesByUser(ctx context.Context, userID string) ([]*AdminProviderLicense, error) {
	var licenses []*AdminProviderLicense
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&licenses).Error
	return licenses, err
}

func (s *RDBAdminStore) ListProviderLicensesByConnection(ctx context.Context, connectionID string) ([]*AdminProviderLicense, error) {
	var licenses []*AdminProviderLicense
	err := s.db.WithContext(ctx).Where("connection_id = ?", connectionID).Order("created_at DESC").Find(&licenses).Error
	return licenses, err
}

func (s *RDBAdminStore) UpdateProviderLicense(ctx context.Context, license *AdminProviderLicense) error {
	license.UpdatedAt = time.Now().UTC()
	return s.db.WithContext(ctx).Save(license).Error
}

func (s *RDBAdminStore) DeleteProviderLicense(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&AdminProviderLicense{}, "id = ?", id).Error
}

func (s *RDBAdminStore) UpdateProviderLicenseStatus(ctx context.Context, id string, status string) error {
	return s.db.WithContext(ctx).Model(&AdminProviderLicense{}).Where("id = ?", id).Updates(map[string]any{
		"status":     status,
		"updated_at": time.Now().UTC(),
	}).Error
}

// AuditLogEntry CRUD

func (s *RDBAdminStore) CreateAuditLogEntry(ctx context.Context, entry *AdminAuditLogEntry) error {
	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}
	entry.CreatedAt = time.Now().UTC()
	return s.db.WithContext(ctx).Create(entry).Error
}

func (s *RDBAdminStore) GetAuditLogEntry(ctx context.Context, id string) (*AdminAuditLogEntry, error) {
	var entry AdminAuditLogEntry
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&entry).Error; err != nil {
		return nil, err
	}
	return &entry, nil
}

func (s *RDBAdminStore) ListAuditLogEntries(ctx context.Context, page int, pageSize int) ([]*AdminAuditLogEntry, int64, error) {
	var entries []*AdminAuditLogEntry
	var total int64

	if err := s.db.WithContext(ctx).Model(&AdminAuditLogEntry{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	err := s.db.WithContext(ctx).Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&entries).Error
	return entries, total, err
}

func (s *RDBAdminStore) ListAuditLogEntriesByConnection(ctx context.Context, connectionID string, page int, pageSize int) ([]*AdminAuditLogEntry, int64, error) {
	var entries []*AdminAuditLogEntry
	var total int64

	if err := s.db.WithContext(ctx).Model(&AdminAuditLogEntry{}).Where("connection_id = ?", connectionID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	err := s.db.WithContext(ctx).Where("connection_id = ?", connectionID).Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&entries).Error
	return entries, total, err
}

// SyncState

func (s *RDBAdminStore) CreateOrUpdateSyncState(ctx context.Context, state *AdminSyncState) error {
	now := time.Now().UTC()
	state.UpdatedAt = now
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "connection_id"}},
		UpdateAll: true,
	}).Create(state).Error
}

func (s *RDBAdminStore) GetSyncStateByConnectionID(ctx context.Context, connectionID string) (*AdminSyncState, error) {
	var state AdminSyncState
	if err := s.db.WithContext(ctx).Where("connection_id = ?", connectionID).First(&state).Error; err != nil {
		return nil, err
	}
	return &state, nil
}
