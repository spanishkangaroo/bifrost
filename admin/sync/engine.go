package sync

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/maximhq/bifrost/admin/audit"
	"github.com/maximhq/bifrost/admin/provider"
	"github.com/maximhq/bifrost/framework/adminstore"
	"github.com/maximhq/bifrost/framework/encrypt"
)

type Engine struct {
	store      adminstore.AdminStore
	registry   *provider.Registry
	reconciler *Reconciler
	logger     *audit.Logger
	mu         sync.Mutex
	running    map[string]bool
}

func NewEngine(store adminstore.AdminStore, registry *provider.Registry, logger *audit.Logger) *Engine {
	return &Engine{
		store:      store,
		registry:   registry,
		reconciler: NewReconciler(store, logger),
		logger:     logger,
		running:    make(map[string]bool),
	}
}

func (e *Engine) SyncConnection(ctx context.Context, connectionID string) (*SyncResult, error) {
	e.mu.Lock()
	if e.running[connectionID] {
		e.mu.Unlock()
		return nil, fmt.Errorf("sync already running for connection %s", connectionID)
	}
	e.running[connectionID] = true
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		delete(e.running, connectionID)
		e.mu.Unlock()
	}()

	conn, err := e.store.GetProviderConnection(ctx, connectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get connection: %w", err)
	}

	if conn.Status == "disconnected" {
		return nil, fmt.Errorf("connection %s is disconnected", connectionID)
	}

	apiKey, err := encrypt.Decrypt(conn.APIKeyEncrypted)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt API key: %w", err)
	}

	prov, err := e.registry.Get(conn.Provider)
	if err != nil {
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}

	now := time.Now().UTC()
	state := &adminstore.AdminSyncState{
		ConnectionID: connectionID,
		SyncStatus:   "running",
		UpdatedAt:    now,
	}
	if err := e.store.CreateOrUpdateSyncState(ctx, state); err != nil {
		return nil, fmt.Errorf("failed to update sync state: %w", err)
	}

	result, err := e.reconciler.Reconcile(ctx, connectionID, prov, apiKey)

	state.UpdatedAt = time.Now().UTC()
	if err != nil {
		state.SyncStatus = "failed"
		state.Error = err.Error()
		_ = e.store.CreateOrUpdateSyncState(ctx, state)
		_ = e.store.UpdateProviderConnectionStatus(ctx, connectionID, "error")
		_ = e.store.CreateAuditLogEntry(ctx, &adminstore.AdminAuditLogEntry{
			ID:           uuid.New().String(),
			ConnectionID: connectionID,
			Actor:        "sync_engine",
			Action:       "sync_provider",
			TargetType:   "connection",
			TargetID:     connectionID,
			Status:       "failed",
			Error:        err.Error(),
			CreatedAt:    time.Now().UTC(),
		})
		return nil, err
	}

	state.SyncStatus = "idle"
	state.UsersSynced = result.UsersInserted + result.UsersUpdated
	state.LicensesSynced = result.LicensesInserted + result.LicensesUpdated
	state.LastIncrementalSync = now
	state.Error = ""
	_ = e.store.CreateOrUpdateSyncState(ctx, state)
	_ = e.store.UpdateProviderConnectionStatus(ctx, connectionID, "active")

	_ = e.store.CreateAuditLogEntry(ctx, &adminstore.AdminAuditLogEntry{
		ID:           uuid.New().String(),
		ConnectionID: connectionID,
		Actor:        "sync_engine",
		Action:       "sync_provider",
		TargetType:   "connection",
		TargetID:     connectionID,
		Status:       "success",
		ParsedDiff:   buildAuditDiff(result),
		CreatedAt:    time.Now().UTC(),
	})

	return result, nil
}

func (e *Engine) SyncAll(ctx context.Context) (map[string]*SyncResult, error) {
	conns, err := e.store.ListProviderConnections(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list connections: %w", err)
	}

	results := make(map[string]*SyncResult)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, conn := range conns {
		if conn.Status == "disconnected" {
			continue
		}
		wg.Add(1)
		go func(c *adminstore.AdminProviderConnection) {
			defer wg.Done()
			result, err := e.SyncConnection(ctx, c.ID)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				results[c.ID] = nil
			} else {
				results[c.ID] = result
			}
		}(conn)
	}

	wg.Wait()
	return results, nil
}
