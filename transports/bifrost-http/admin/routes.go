package admin

import (
	"github.com/fasthttp/router"
	"github.com/maximhq/bifrost/core/schemas"
	"github.com/valyala/fasthttp"
)

func (h *Handler) RegisterRoutes(r *router.Router, middlewares ...schemas.BifrostHTTPMiddleware) {
	auth := make([]schemas.BifrostHTTPMiddleware, 0, len(middlewares)+1)
	auth = append(auth, func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return APIKeyMiddleware(next)
	})
	auth = append(auth, middlewares...)

	r.POST("/api/admin/providers/connect", chain(h.connectProvider, auth...))
	r.GET("/api/admin/providers", chain(h.listProviders, auth...))
	r.GET("/api/admin/providers/{id}", chain(h.getProvider, auth...))
	r.POST("/api/admin/providers/{id}/disconnect", chain(h.disconnectProvider, auth...))
	r.POST("/api/admin/providers/{id}/sync", chain(h.syncProvider, auth...))
	r.GET("/api/admin/providers/{id}/sync/status", chain(h.syncStatus, auth...))

	r.GET("/api/admin/providers/{id}/users", chain(h.listUsers, auth...))
	r.GET("/api/admin/providers/{id}/users/{externalId}", chain(h.getUser, auth...))
	r.POST("/api/admin/providers/{id}/users/invite", chain(h.inviteUser, auth...))
	r.DELETE("/api/admin/providers/{id}/users/{externalId}", chain(h.removeUser, auth...))

	r.GET("/api/admin/providers/{id}/users/{userId}/licenses", chain(h.listLicenses, auth...))
	r.POST("/api/admin/providers/{id}/licenses/assign", chain(h.assignLicense, auth...))
	r.DELETE("/api/admin/providers/{id}/licenses/{licenseId}", chain(h.revokeLicense, auth...))

	r.GET("/api/admin/audit", chain(h.listAudit, auth...))
	r.GET("/api/admin/audit/{id}", chain(h.getAuditEntry, auth...))
}

func chain(handler fasthttp.RequestHandler, middlewares ...schemas.BifrostHTTPMiddleware) fasthttp.RequestHandler {
	return chainMiddlewares(handler, middlewares...)
}

func chainMiddlewares(handler fasthttp.RequestHandler, middlewares ...schemas.BifrostHTTPMiddleware) fasthttp.RequestHandler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
