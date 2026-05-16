package admin

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/maximhq/bifrost/admin/audit"
	"github.com/maximhq/bifrost/admin/provider"
	"github.com/maximhq/bifrost/admin/sync"
	"github.com/maximhq/bifrost/framework/adminstore"
	"github.com/maximhq/bifrost/framework/encrypt"
	"github.com/valyala/fasthttp"
)

type Handler struct {
	store  adminstore.AdminStore
	engine *sync.Engine
	reg    *provider.Registry
}

func NewHandler(store adminstore.AdminStore, engine *sync.Engine, reg *provider.Registry) *Handler {
	return &Handler{store: store, engine: engine, reg: reg}
}

// --- Provider Connections ---

type ConnectRequest struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
	APIKey   string `json:"api_key"`
}

func (h *Handler) connectProvider(ctx *fasthttp.RequestCtx) {
	var req ConnectRequest
	if err := ReadJSON(ctx, &req); err != nil {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"invalid request: %v"}`, err))
		return
	}

	if req.Provider == "" || req.Name == "" || req.APIKey == "" {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		ctx.SetBodyString(`{"error":"provider, name, and api_key are required"}`)
		return
	}

	prov, err := h.reg.Get(req.Provider)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	orgInfo, err := prov.ValidateCredentials(context.Background(), req.APIKey)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusUnauthorized)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"invalid credentials: %v"}`, err))
		return
	}

	encrypted, err := encrypt.Encrypt(req.APIKey)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"failed to encrypt key: %v"}`, err))
		return
	}

	conn := &adminstore.AdminProviderConnection{
		Provider:       req.Provider,
		Name:           req.Name,
		APIKeyEncrypted: encrypted,
		Status:         "active",
	}
	if err := h.store.CreateProviderConnection(context.Background(), conn); err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"failed to create connection: %v"}`, err))
		return
	}

	metadata := map[string]any{}
	if orgInfo != nil {
		metadata["org_id"] = orgInfo.ID
		metadata["org_name"] = orgInfo.Name
	}
	conn.ParsedMetadata = metadata
	_ = h.store.UpdateProviderConnection(context.Background(), conn)

	_ = h.store.CreateAuditLogEntry(context.Background(), &adminstore.AdminAuditLogEntry{
		ID:           uuid.New().String(),
		ConnectionID: conn.ID,
		Actor:        "admin_api",
		Action:       audit.ActionConnectProvider,
		TargetType:   "connection",
		TargetID:     conn.ID,
		Status:       "success",
		ParsedDiff:   map[string]any{"provider": req.Provider, "name": req.Name},
	})

	ctx.SetStatusCode(fasthttp.StatusCreated)
	SendJSON(ctx, toConnResponse(conn))
}

func (h *Handler) listProviders(ctx *fasthttp.RequestCtx) {
	conns, err := h.store.ListProviderConnections(context.Background())
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	items := make([]connResponse, 0, len(conns))
	for _, c := range conns {
		items = append(items, toConnResponse(c))
	}

	SendJSON(ctx, map[string]interface{}{
		"providers": items,
		"total":     len(items),
	})
}

func (h *Handler) getProvider(ctx *fasthttp.RequestCtx) {
	id := PathParam(ctx, "id")
	conn, err := h.store.GetProviderConnection(context.Background(), id)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}
	SendJSON(ctx, toConnResponse(conn))
}

func (h *Handler) disconnectProvider(ctx *fasthttp.RequestCtx) {
	id := PathParam(ctx, "id")
	if err := h.store.UpdateProviderConnectionStatus(context.Background(), id, "disconnected"); err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	_ = h.store.CreateAuditLogEntry(context.Background(), &adminstore.AdminAuditLogEntry{
		ID:           uuid.New().String(),
		ConnectionID: id,
		Actor:        "admin_api",
		Action:       audit.ActionDisconnectProvider,
		TargetType:   "connection",
		TargetID:     id,
		Status:       "success",
	})

	ctx.SetStatusCode(fasthttp.StatusOK)
	ctx.SetBodyString(`{"status":"disconnected"}`)
}

func (h *Handler) syncProvider(ctx *fasthttp.RequestCtx) {
	id := PathParam(ctx, "id")
	result, err := h.engine.SyncConnection(context.Background(), id)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	SendJSON(ctx, result)
}

func (h *Handler) syncStatus(ctx *fasthttp.RequestCtx) {
	id := PathParam(ctx, "id")
	state, err := h.store.GetSyncStateByConnectionID(context.Background(), id)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}
	SendJSON(ctx, state)
}

// --- Users ---

func (h *Handler) listUsers(ctx *fasthttp.RequestCtx) {
	connID := PathParam(ctx, "id")
	users, err := h.store.ListProviderUsersByConnection(context.Background(), connID)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	items := make([]userResponse, 0, len(users))
	for _, u := range users {
		licenses, _ := h.store.ListProviderLicensesByUser(context.Background(), u.ID)
		licResp := make([]licenseResponse, 0, len(licenses))
		for _, l := range licenses {
			licResp = append(licResp, toLicenseResponse(l))
		}
		ur := toUserResponse(u)
		ur.Licenses = licResp
		items = append(items, ur)
	}

	SendJSON(ctx, map[string]interface{}{
		"users": items,
		"total": len(items),
	})
}

func (h *Handler) getUser(ctx *fasthttp.RequestCtx) {
	connID := PathParam(ctx, "id")
	externalID := PathParam(ctx, "externalId")
	user, err := h.store.GetProviderUserByExternalID(context.Background(), connID, externalID)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	licenses, _ := h.store.ListProviderLicensesByUser(context.Background(), user.ID)
	licResp := make([]licenseResponse, 0, len(licenses))
	for _, l := range licenses {
		licResp = append(licResp, toLicenseResponse(l))
	}

	ur := toUserResponse(user)
	ur.Licenses = licResp
	SendJSON(ctx, ur)
}

type InviteRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

func (h *Handler) inviteUser(ctx *fasthttp.RequestCtx) {
	connID := PathParam(ctx, "id")
	var req InviteRequest
	if err := ReadJSON(ctx, &req); err != nil {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"invalid request: %v"}`, err))
		return
	}

	conn, err := h.store.GetProviderConnection(context.Background(), connID)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	prov, err := h.reg.Get(conn.Provider)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	apiKey, err := encrypt.Decrypt(conn.APIKeyEncrypted)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	role := req.Role
	if role == "" {
		role = "member"
	}

	pu, err := prov.InviteUser(context.Background(), apiKey, req.Email, role)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	dbUser := &adminstore.AdminProviderUser{
		ConnectionID: connID,
		ExternalID:   pu.ExternalID,
		Email:        pu.Email,
		Name:         pu.Name,
		Role:         pu.Role,
		Status:       pu.Status,
		ParsedRawData: pu.RawData,
	}
	if err := h.store.CreateProviderUser(context.Background(), dbUser); err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	_ = h.store.CreateAuditLogEntry(context.Background(), &adminstore.AdminAuditLogEntry{
		ID:           uuid.New().String(),
		ConnectionID: connID,
		Actor:        "admin_api",
		Action:       audit.ActionInviteUser,
		TargetType:   "user",
		TargetID:     dbUser.ID,
		Status:       "success",
	})

	ctx.SetStatusCode(fasthttp.StatusCreated)
	SendJSON(ctx, toUserResponse(dbUser))
}

func (h *Handler) removeUser(ctx *fasthttp.RequestCtx) {
	connID := PathParam(ctx, "id")
	externalID := PathParam(ctx, "externalId")

	conn, err := h.store.GetProviderConnection(context.Background(), connID)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	prov, err := h.reg.Get(conn.Provider)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	apiKey, err := encrypt.Decrypt(conn.APIKeyEncrypted)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	if err := prov.RemoveUser(context.Background(), apiKey, externalID); err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	user, _ := h.store.GetProviderUserByExternalID(context.Background(), connID, externalID)
	if user != nil {
		_ = h.store.UpdateProviderUserStatus(context.Background(), user.ID, "deactivated")
		_ = h.store.CreateAuditLogEntry(context.Background(), &adminstore.AdminAuditLogEntry{
			ID:           uuid.New().String(),
			ConnectionID: connID,
			Actor:        "admin_api",
			Action:       audit.ActionRemoveUser,
			TargetType:   "user",
			TargetID:     user.ID,
			Status:       "success",
		})
	}

	ctx.SetStatusCode(fasthttp.StatusOK)
	ctx.SetBodyString(`{"status":"removed"}`)
}

// --- Licenses ---

func (h *Handler) listLicenses(ctx *fasthttp.RequestCtx) {
	userID := PathParam(ctx, "userId")

	licenses, err := h.store.ListProviderLicensesByUser(context.Background(), userID)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	items := make([]licenseResponse, 0, len(licenses))
	for _, l := range licenses {
		items = append(items, toLicenseResponse(l))
	}

	SendJSON(ctx, map[string]interface{}{
		"licenses": items,
		"total":    len(items),
	})
}

type AssignLicenseRequest struct {
	UserID     string         `json:"user_id"`
	LicenseType string        `json:"license_type"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

func (h *Handler) assignLicense(ctx *fasthttp.RequestCtx) {
	connID := PathParam(ctx, "id")
	var req AssignLicenseRequest
	if err := ReadJSON(ctx, &req); err != nil {
		ctx.SetStatusCode(fasthttp.StatusBadRequest)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"invalid request: %v"}`, err))
		return
	}

	conn, err := h.store.GetProviderConnection(context.Background(), connID)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	prov, err := h.reg.Get(conn.Provider)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	apiKey, err := encrypt.Decrypt(conn.APIKeyEncrypted)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	user, err := h.store.GetProviderUser(context.Background(), req.UserID)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	pl, err := prov.AssignLicense(context.Background(), apiKey, user.ExternalID, req.LicenseType, req.Metadata)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	dbLic := &adminstore.AdminProviderLicense{
		ConnectionID: connID,
		UserID:       req.UserID,
		LicenseType:  pl.LicenseType,
		ExternalID:   pl.ExternalID,
		Name:         pl.Name,
		Status:       pl.Status,
		ParsedMetadata: pl.Metadata,
	}
	if err := h.store.CreateProviderLicense(context.Background(), dbLic); err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	_ = h.store.CreateAuditLogEntry(context.Background(), &adminstore.AdminAuditLogEntry{
		ID:           uuid.New().String(),
		ConnectionID: connID,
		Actor:        "admin_api",
		Action:       audit.ActionAssignLicense,
		TargetType:   "license",
		TargetID:     dbLic.ID,
		Status:       "success",
	})

	ctx.SetStatusCode(fasthttp.StatusCreated)
	SendJSON(ctx, toLicenseResponse(dbLic))
}

func (h *Handler) revokeLicense(ctx *fasthttp.RequestCtx) {
	connID := PathParam(ctx, "id")
	licenseID := PathParam(ctx, "licenseId")

	conn, err := h.store.GetProviderConnection(context.Background(), connID)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	prov, err := h.reg.Get(conn.Provider)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	apiKey, err := encrypt.Decrypt(conn.APIKeyEncrypted)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	lic, err := h.store.GetProviderLicense(context.Background(), licenseID)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	if err := prov.RevokeLicense(context.Background(), apiKey, lic.ExternalID); err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	if err := h.store.UpdateProviderLicenseStatus(context.Background(), licenseID, "revoked"); err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	_ = h.store.CreateAuditLogEntry(context.Background(), &adminstore.AdminAuditLogEntry{
		ID:           uuid.New().String(),
		ConnectionID: connID,
		Actor:        "admin_api",
		Action:       audit.ActionRevokeLicense,
		TargetType:   "license",
		TargetID:     licenseID,
		Status:       "success",
	})

	ctx.SetStatusCode(fasthttp.StatusOK)
	ctx.SetBodyString(`{"status":"revoked"}`)
}

// --- Audit ---

func (h *Handler) listAudit(ctx *fasthttp.RequestCtx) {
	page := QueryParamInt(ctx, "page", 1)
	pageSize := QueryParamInt(ctx, "page_size", 50)
	if pageSize > 100 {
		pageSize = 100
	}

	entries, total, err := h.store.ListAuditLogEntries(context.Background(), page, pageSize)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}

	items := make([]auditResponse, 0, len(entries))
	for _, e := range entries {
		items = append(items, toAuditResponse(e))
	}

	SendJSON(ctx, map[string]interface{}{
		"entries": items,
		"total":   total,
		"page":    page,
		"page_size": pageSize,
	})
}

func (h *Handler) getAuditEntry(ctx *fasthttp.RequestCtx) {
	id := PathParam(ctx, "id")
	entry, err := h.store.GetAuditLogEntry(context.Background(), id)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
		return
	}
	SendJSON(ctx, toAuditResponse(entry))
}

// --- Response types ---

type connResponse struct {
	ID        string         `json:"id"`
	Provider  string         `json:"provider"`
	Name      string         `json:"name"`
	Status    string         `json:"status"`
	LastError string         `json:"last_error,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
}

func toConnResponse(c *adminstore.AdminProviderConnection) connResponse {
	return connResponse{
		ID:        c.ID,
		Provider:  c.Provider,
		Name:      c.Name,
		Status:    c.Status,
		LastError: c.LastError,
		Metadata:  c.ParsedMetadata,
		CreatedAt: c.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: c.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

type userResponse struct {
	ID           string            `json:"id"`
	ExternalID   string            `json:"external_id"`
	Email        string            `json:"email"`
	Name         string            `json:"name,omitempty"`
	Role         string            `json:"role"`
	Status       string            `json:"status"`
	Licenses     []licenseResponse `json:"licenses,omitempty"`
	LastSyncedAt string            `json:"last_synced_at"`
	CreatedAt    string            `json:"created_at"`
}

func toUserResponse(u *adminstore.AdminProviderUser) userResponse {
	return userResponse{
		ID:           u.ID,
		ExternalID:   u.ExternalID,
		Email:        u.Email,
		Name:         u.Name,
		Role:         u.Role,
		Status:       u.Status,
		LastSyncedAt: u.LastSyncedAt.Format("2006-01-02T15:04:05Z"),
		CreatedAt:    u.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

type licenseResponse struct {
	ID          string         `json:"id"`
	LicenseType string         `json:"license_type"`
	ExternalID  string         `json:"external_id,omitempty"`
	Name        string         `json:"name,omitempty"`
	Status      string         `json:"status"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   string         `json:"created_at"`
}

func toLicenseResponse(l *adminstore.AdminProviderLicense) licenseResponse {
	return licenseResponse{
		ID:          l.ID,
		LicenseType: l.LicenseType,
		ExternalID:  l.ExternalID,
		Name:        l.Name,
		Status:      l.Status,
		Metadata:    l.ParsedMetadata,
		CreatedAt:   l.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

type auditResponse struct {
	ID         string         `json:"id"`
	ConnectionID string       `json:"connection_id"`
	Actor      string         `json:"actor"`
	Action     string         `json:"action"`
	TargetType string         `json:"target_type"`
	TargetID   string         `json:"target_id"`
	Status     string         `json:"status"`
	Diff       map[string]any `json:"diff,omitempty"`
	Error      string         `json:"error,omitempty"`
	CreatedAt  string         `json:"created_at"`
}

func toAuditResponse(e *adminstore.AdminAuditLogEntry) auditResponse {
	return auditResponse{
		ID:         e.ID,
		ConnectionID: e.ConnectionID,
		Actor:      e.Actor,
		Action:     e.Action,
		TargetType: e.TargetType,
		TargetID:   e.TargetID,
		Status:     e.Status,
		Diff:       e.ParsedDiff,
		Error:      e.Error,
		CreatedAt:  e.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func SendJSON(ctx *fasthttp.RequestCtx, data interface{}) {
	ctx.SetContentType("application/json")
	if err := json.NewEncoder(ctx).Encode(data); err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(fmt.Sprintf(`{"error":"%v"}`, err))
	}
}
