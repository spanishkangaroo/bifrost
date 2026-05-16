package sync

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/maximhq/bifrost/admin/audit"
	"github.com/maximhq/bifrost/admin/provider"
	"github.com/maximhq/bifrost/framework/adminstore"
)

// SyncResult holds the counts of changes made during a reconciliation run.
type SyncResult struct {
	UsersInserted    int `json:"users_inserted"`
	UsersUpdated     int `json:"users_updated"`
	UsersDeactivated int `json:"users_deactivated"`
	LicensesInserted int `json:"licenses_inserted"`
	LicensesUpdated  int `json:"licenses_updated"`
	LicensesRevoked  int `json:"licenses_revoked"`
}

// Reconciler compares provider-side state with local DB state and applies deltas.
type Reconciler struct {
	store  adminstore.AdminStore
	logger *audit.Logger
}

// NewReconciler creates a new reconciler.
func NewReconciler(store adminstore.AdminStore, logger *audit.Logger) *Reconciler {
	return &Reconciler{store: store, logger: logger}
}

// Reconcile fetches users and licenses from the provider and reconciles them
// with the local database. Returns a SyncResult with change counts.
func (r *Reconciler) Reconcile(ctx context.Context, connID string, prov provider.Provider, apiKey string) (*SyncResult, error) {
	result := &SyncResult{}

	// 1. Fetch all users from provider
	provUsers, err := prov.ListUsers(ctx, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to list users from provider: %w", err)
	}

	// 2. Fetch existing users from DB
	dbUsers, err := r.store.ListProviderUsersByConnection(ctx, connID)
	if err != nil {
		return nil, fmt.Errorf("failed to list users from DB: %w", err)
	}

	// 3. Build maps for comparison
	provUserMap := make(map[string]*provider.ProviderUser)
	for _, u := range provUsers {
		provUserMap[u.ExternalID] = u
	}

	dbUserMap := make(map[string]*adminstore.AdminProviderUser)
	for _, u := range dbUsers {
		dbUserMap[u.ExternalID] = u
	}

	seenExternalIDs := make(map[string]bool)

		for extID, provUser := range provUserMap {
			seenExternalIDs[extID] = true
			if dbUser, exists := dbUserMap[extID]; exists {
				if dbUser.Email != provUser.Email || dbUser.Name != provUser.Name || dbUser.Role != provUser.Role || dbUser.Status == "deactivated" {
				dbUser.Email = provUser.Email
				dbUser.Name = provUser.Name
				dbUser.Role = provUser.Role
				dbUser.Status = provUser.Status
				if dbUser.Status == "" {
					dbUser.Status = provider.UserStatusActive
				}
				dbUser.LastSyncedAt = time.Now().UTC()
				dbUser.ParsedRawData = provUser.RawData
				if err := r.store.UpdateProviderUser(ctx, dbUser); err != nil {
					r.logSyncError(ctx, connID, "update_user", dbUser.ID, err)
					continue
				}
				result.UsersUpdated++
			} else {
				dbUser.LastSyncedAt = time.Now().UTC()
				dbUser.ParsedRawData = provUser.RawData
				if err := r.store.UpdateProviderUser(ctx, dbUser); err != nil {
					r.logSyncError(ctx, connID, "update_user", dbUser.ID, err)
				}
			}
		} else {
			status := provUser.Status
			if status == "" {
				status = provider.UserStatusActive
			}
			newUser := &adminstore.AdminProviderUser{
				ConnectionID: connID,
				ExternalID:   provUser.ExternalID,
				Email:        provUser.Email,
				Name:         provUser.Name,
				Role:         provUser.Role,
				Status:       status,
				LastSyncedAt: time.Now().UTC(),
				ParsedRawData: provUser.RawData,
			}
			if err := r.store.CreateProviderUser(ctx, newUser); err != nil {
				r.logSyncError(ctx, connID, "create_user", "", err)
				continue
			}
			result.UsersInserted++
			// Refresh dbUserMap with the new user for license reconciliation
			dbUserMap[newUser.ExternalID] = newUser
		}
	}

	// 5. Soft-delete users no longer in provider
	for extID, dbUser := range dbUserMap {
		if !seenExternalIDs[extID] && dbUser.Status != "deactivated" {
			if err := r.store.UpdateProviderUserStatus(ctx, dbUser.ID, "deactivated"); err != nil {
				r.logSyncError(ctx, connID, "deactivate_user", dbUser.ID, err)
				continue
			}
			result.UsersDeactivated++
		}
	}

	// 6. Reconcile licenses for each active user
	for extID, dbUser := range dbUserMap {
		if dbUser.Status == "deactivated" {
			continue
		}
		provLicenses, err := prov.ListLicenses(ctx, apiKey, extID)
		if err != nil {
			r.logSyncError(ctx, connID, "list_licenses", dbUser.ID, err)
			continue
		}

		// Fetch existing licenses for this user
		dbLicenses, err := r.store.ListProviderLicensesByUser(ctx, dbUser.ID)
		if err != nil {
			r.logSyncError(ctx, connID, "list_db_licenses", dbUser.ID, err)
			continue
		}

		provLicMap := make(map[string]*provider.ProviderLicense)
		for _, lic := range provLicenses {
			provLicMap[lic.ExternalID] = lic
		}

		dbLicMap := make(map[string]*adminstore.AdminProviderLicense)
		for _, lic := range dbLicenses {
			dbLicMap[lic.ExternalID] = lic
		}

		seenLicIDs := make(map[string]bool)

		// Insert new or update existing licenses
		for extLicID, provLic := range provLicMap {
			seenLicIDs[extLicID] = true
			if dbLic, exists := dbLicMap[extLicID]; exists {
				if dbLic.LicenseType != provLic.LicenseType || dbLic.Name != provLic.Name || dbLic.Status != provLic.Status {
					dbLic.LicenseType = provLic.LicenseType
					dbLic.Name = provLic.Name
					dbLic.Status = provLic.Status
					dbLic.ParsedMetadata = provLic.Metadata
					if err := r.store.UpdateProviderLicense(ctx, dbLic); err != nil {
						r.logSyncError(ctx, connID, "update_license", dbLic.ID, err)
						continue
					}
					result.LicensesUpdated++
				}
			} else {
				status := provLic.Status
				if status == "" {
					status = provider.LicenseStatusActive
				}
				newLic := &adminstore.AdminProviderLicense{
					ConnectionID: connID,
					UserID:       dbUser.ID,
					LicenseType:  provLic.LicenseType,
					ExternalID:   provLic.ExternalID,
					Name:         provLic.Name,
					Status:       status,
					ParsedMetadata: provLic.Metadata,
				}
				if err := r.store.CreateProviderLicense(ctx, newLic); err != nil {
					r.logSyncError(ctx, connID, "create_license", "", err)
					continue
				}
				result.LicensesInserted++
			}
		}

		// Revoke licenses no longer in provider
		for extLicID, dbLic := range dbLicMap {
			if !seenLicIDs[extLicID] && dbLic.Status == provider.LicenseStatusActive {
				if err := r.store.UpdateProviderLicenseStatus(ctx, dbLic.ID, provider.LicenseStatusRevoked); err != nil {
					r.logSyncError(ctx, connID, "revoke_license", dbLic.ID, err)
					continue
				}
				result.LicensesRevoked++
			}
		}
	}

	return result, nil
}

func (r *Reconciler) logSyncError(ctx context.Context, connID, action, targetID string, err error) {
	entry := adminstore.AdminAuditLogEntry{
		ID:           uuid.New().String(),
		ConnectionID: connID,
		Actor:        "sync_engine",
		Action:       "sync_provider",
		TargetType:   "connection",
		TargetID:     connID,
		Status:       "failed",
		Error:        fmt.Sprintf("%s: %v", action, err),
		CreatedAt:    time.Now().UTC(),
		ParsedDiff:   map[string]any{"action": action, "target_id": targetID},
	}
	if createErr := r.store.CreateAuditLogEntry(ctx, &entry); createErr != nil {
		// If we can't even log the error, just skip
	}
}

// buildAuditDiff creates a JSON-serializable diff for the audit log.
func buildAuditDiff(result *SyncResult) map[string]any {
	data, _ := json.Marshal(result)
	var diff map[string]any
	_ = json.Unmarshal(data, &diff)
	return diff
}
