package httpapi

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/campusos/CampusOS/internal/modules/core/identity/permissioncode"
	platformroute "github.com/campusos/CampusOS/internal/platform/route"
	"github.com/campusos/CampusOS/pkg/auth"
	"github.com/campusos/CampusOS/pkg/middleware"
	"github.com/campusos/CampusOS/pkg/observability"
	"github.com/gin-gonic/gin"
)

// Router exposes the real Gin engine together with the route ownership
// inventory produced by the same calls that register handlers.
type Router struct {
	*gin.Engine
	registry *platformroute.Registry
}

func newRouter(engine *gin.Engine, registry *platformroute.Registry) *Router {
	if len(engine.Routes()) != len(registry.Descriptors()) {
		panic(fmt.Sprintf("HTTP route registry mismatch: gin=%d registry=%d", len(engine.Routes()), len(registry.Descriptors())))
	}
	return &Router{Engine: engine, registry: registry}
}

func (r *Router) RouteDescriptors() []platformroute.Descriptor {
	return r.registry.Descriptors()
}

type ownedGroup struct {
	group            *gin.RouterGroup
	registry         *platformroute.Registry
	audience         platformroute.Audience
	permissions      middleware.PermissionChecker
	adminAccess      middleware.AdminAccessChecker
	adminMFA         middleware.AdminMFAChecker
	adminJWT         *auth.JWTManager
	adminSessions    middleware.AdminDomainSessionVerifier
	adminCodes       middleware.AdminCodeChecker
	permission       string
	permissionCode   string
	operation        string
	legacyOperations []string
	scopeType        string
}

// SetAdminDomain wires the V12-02d admin identity domain into the owned
// admin group; it replaces the legacy admission-based gate.
func (g *ownedGroup) SetAdminDomain(jwt *auth.JWTManager, sessions middleware.AdminDomainSessionVerifier, codes middleware.AdminCodeChecker) {
	if g == nil {
		return
	}
	g.adminJWT, g.adminSessions, g.adminCodes = jwt, sessions, codes
}

func newOwnedGroup(group *gin.RouterGroup, registry *platformroute.Registry, audience platformroute.Audience, permissions middleware.PermissionChecker, adminAccess ...middleware.AdminAccessChecker) *ownedGroup {
	var admission middleware.AdminAccessChecker
	if len(adminAccess) > 0 {
		admission = adminAccess[0]
	}
	return &ownedGroup{group: group, registry: registry, audience: audience, permissions: permissions, adminAccess: admission}
}

func (g *ownedGroup) Use(handlers ...gin.HandlerFunc) { g.group.Use(handlers...) }

func (g *ownedGroup) SetAdminMFA(checker middleware.AdminMFAChecker) {
	if g != nil {
		g.adminMFA = checker
	}
}

func (g *ownedGroup) Permission(resource, action string) *ownedGroup {
	copy := *g
	copy.permission = strings.TrimSpace(resource) + ":" + strings.TrimSpace(action)
	copy.permissionCode = permissioncode.FromLegacy(resource, action)
	return &copy
}

// PermissionCode binds a v10 stable permission while retaining the legacy
// resource:action pair for rolling upgrades and legacy audit correlation.
func (g *ownedGroup) PermissionCode(code string) *ownedGroup {
	copy := *g
	code = strings.TrimSpace(code)
	copy.permissionCode = code
	if resource, action, ok := permissioncode.LegacyForCode(code); ok {
		copy.permission = resource + ":" + action
	}
	return &copy
}

// Operation lets new or renamed routes declare a stable transport operation.
// Existing routes receive an equally stable handler-based operation until they
// are explicitly named in their owning module.
func (g *ownedGroup) Operation(code string) *ownedGroup {
	copy := *g
	copy.operation = strings.TrimSpace(code)
	return &copy
}

// LegacyOperationAlias records a previously published transport operation
// without using that value as the authoritative database key.
func (g *ownedGroup) LegacyOperationAlias(code string) *ownedGroup {
	copy := *g
	copy.legacyOperations = append(append([]string(nil), g.legacyOperations...), strings.TrimSpace(code))
	return &copy
}

// Scoped declares that a route's concrete authorization scope is derived by
// its service from the persisted resource, rather than from request input.
func (g *ownedGroup) Scoped(scopeType string) *ownedGroup {
	copy := *g
	copy.scopeType = strings.TrimSpace(scopeType)
	return &copy
}

func (g *ownedGroup) GET(path string, handlers ...gin.HandlerFunc) {
	g.handle("GET", path, handlers...)
}
func (g *ownedGroup) POST(path string, handlers ...gin.HandlerFunc) {
	g.handle("POST", path, handlers...)
}
func (g *ownedGroup) PUT(path string, handlers ...gin.HandlerFunc) {
	g.handle("PUT", path, handlers...)
}
func (g *ownedGroup) PATCH(path string, handlers ...gin.HandlerFunc) {
	g.handle("PATCH", path, handlers...)
}
func (g *ownedGroup) DELETE(path string, handlers ...gin.HandlerFunc) {
	g.handle("DELETE", path, handlers...)
}

func (g *ownedGroup) handle(method, path string, handlers ...gin.HandlerFunc) {
	if len(handlers) == 0 {
		panic("HTTP route requires a handler")
	}
	fullPath := strings.TrimSuffix(g.group.BasePath(), "/")
	if strings.TrimSpace(path) != "" {
		fullPath += "/" + strings.TrimPrefix(path, "/")
	}
	handlerName := runtimeFunctionName(handlers[len(handlers)-1])
	owner := moduleOwner(handlerName, fullPath)
	operation := g.operation
	if operation == "" {
		// Existing routes retain their URL-derived operation as a compatibility
		// baseline. New/high-risk routes declare Operation explicitly; no new
		// route may rely on a URL-derived identifier after the v10 transition.
		operation = routeDescriptorID(method, fullPath)
	}
	if operation == "" {
		panic(fmt.Sprintf("HTTP route %s %s has no operation code", method, fullPath))
	}
	permission := g.permission
	permissionCode := g.permissionCode
	if g.audience == platformroute.AudienceAdmin {
		parts := strings.SplitN(permission, ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			panic(fmt.Sprintf("admin route %s %s requires permission metadata", method, path))
		}
		if permissionCode == "" {
			permissionCode = permissioncode.FromLegacy(parts[0], parts[1])
		}
		if permissionCode == "" {
			panic(fmt.Sprintf("admin route %s %s requires permission code metadata", method, path))
		}
		// V12-02d: admin routes authorize through the admin domain's own role
		// bindings; the legacy user catalog and admission gate are gone.
		permissionMiddleware := middleware.RequireAdminDomainPermission(g.adminCodes, permissionCode)
		admissionMiddleware := func(c *gin.Context) { c.Next() }
		if g.scopeType != "" {
			permissionMiddleware = middleware.RequireAdminDomainPermission(g.adminCodes, permissionCode)
		}
		handlers = append([]gin.HandlerFunc{admissionMiddleware, permissionMiddleware}, handlers...)
	}
	legacyAliases := []string{routeDescriptorID(method, fullPath), "httpapi." + strings.TrimPrefix(routeDescriptorID(method, fullPath), "http.")}
	for _, alias := range g.legacyOperations {
		alias = strings.TrimSpace(alias)
		if alias == "" || alias == operation || containsString(legacyAliases, alias) {
			continue
		}
		legacyAliases = append(legacyAliases, alias)
	}
	descriptor := platformroute.Descriptor{
		ID:             routeDescriptorID(method, fullPath),
		OperationCode:  operation,
		LegacyAliases:  legacyAliases,
		Owner:          owner,
		Method:         method,
		Path:           fullPath,
		Audience:       g.audience,
		Permission:     permission,
		PermissionCode: permissionCode,
		FeatureID:      routeFeature(fullPath),
	}
	switch g.audience {
	case platformroute.AudiencePublic:
		descriptor.Auth = "none"
		descriptor.Audit = "request-log-read"
	case platformroute.AudienceAuthenticated:
		descriptor.Auth = "jwt"
		descriptor.Audit = "request-log"
	case platformroute.AudienceIntegration:
		descriptor.Auth = "integration-digest+current-facts+whitelist+source-acl"
		descriptor.Audit = "required-command+outbox"
	case platformroute.AudienceAdmin:
		if g.scopeType == "" {
			descriptor.Auth = "jwt+admin-account+permission"
		} else {
			descriptor.Auth = "jwt+admin-account-or-scope+permission"
		}
		descriptor.Audit = "request-log"
	}
	if strings.HasPrefix(fullPath, "/api/v1/moderation/") {
		descriptor.Audit = "moderation-audit"
	}
	if strings.HasPrefix(fullPath, "/api/v1/auth/password-reset/") || fullPath == "/api/v1/auth/recovery/complete" {
		descriptor.Audit = "identity-recovery-audit"
	}
	if strings.HasPrefix(fullPath, "/api/v1/auth/email-binding/") {
		descriptor.Auth = "jwt+csrf"
		descriptor.Audit = "identity-recovery-audit"
	}
	if strings.HasPrefix(fullPath, "/api/v1/auth/mfa/") {
		descriptor.Audit = "identity-session-audit"
		if fullPath != "/api/v1/auth/mfa/login/complete" && method != "GET" {
			descriptor.Auth = "jwt+csrf"
		}
	}
	if strings.HasPrefix(fullPath, "/api/v1/identity/") {
		descriptor.Audit = "identity-recovery-audit"
	}
	if strings.HasPrefix(operation, "http.ai.") {
		descriptor.Auth = "jwt+current-admin-session+permission"
		descriptor.Audit = "none"
		if method != "GET" {
			descriptor.Auth += "+recent-mfa+browser-csrf"
			descriptor.Audit = "required-command+outbox"
		}
	}
	if strings.HasPrefix(operation, "http.web_companion.agent.") {
		descriptor.Auth = "opaque-client-token+current-bound-user-session+package-grant+user-consent"
		if operation == "http.web_companion.agent.connect" {
			descriptor.Auth = "one-use-client-pair+current-bound-user-session+package-grant+user-consent"
		}
		descriptor.Audit = "request-log-no-content"
	}
	if operation == "http.web_companion.user.download" {
		descriptor.Auth = "jwt+current-user-session"
		descriptor.Audit = "request-log-read"
	}
	if operation == "http.plugin.v5.user.ui_action" {
		descriptor.Auth = "jwt+current-user-session+current-ui-proof+package-grant+user-consent+browser-csrf"
		descriptor.Audit = "request-log-no-content"
	}
	if operation == "http.plugin.v5.ui_asset" {
		descriptor.Auth = "opaque-ui-lease+current-user-or-admin-session"
		descriptor.Audit = "request-log-no-content"
	}
	if strings.HasPrefix(operation, "http.platform.runtime_config.") {
		descriptor.Auth = "jwt+current-admin-session+permission"
		descriptor.Audit = "none"
		if method != "GET" {
			descriptor.Auth += "+recent-mfa-or-current-password+browser-csrf"
			descriptor.Audit = "required-intent-audit+outbox"
		}
	}
	if strings.HasPrefix(operation, "http.platform.database_backup.") {
		descriptor.Auth = "jwt+current-admin-session+permission"
		descriptor.Audit = "none"
		if method != "GET" {
			descriptor.Auth += "+recent-mfa+browser-csrf"
			descriptor.Audit = "required-intent-audit+outbox"
		}
	}
	if strings.HasPrefix(operation, "http.knowledge.") {
		descriptor.Auth = "none+current-origin-policy"
		descriptor.Audit = "none"
		if g.audience == platformroute.AudienceAdmin {
			descriptor.Auth = "jwt+current-admin-session+permission"
			if method != "GET" {
				descriptor.Auth += "+recent-mfa+browser-csrf"
				descriptor.Audit = "required-command+outbox"
			}
		}
		if strings.HasPrefix(operation, "http.knowledge.private.") {
			descriptor.Auth = "jwt+current-user-session+document-owner"
			if operation != "http.knowledge.private.source.preflight" {
				descriptor.Auth = "jwt+current-user-session+source-owner"
			}

			if operation == "http.knowledge.private.select" || operation == "http.knowledge.private.withdraw" || operation == "http.knowledge.private.retry" {
				descriptor.Audit = "required-command+outbox"
			}
		}
	}
	if strings.HasPrefix(operation, "http.identity.integration.") {
		descriptor.Auth = "jwt+current-admin-session+permission+recent-mfa+browser-csrf"
		descriptor.Audit = "required-command+outbox"
		if method == "GET" {
			descriptor.Auth = "jwt+current-admin-session+permission"
			descriptor.Audit = "none"
		}
	}
	if operation == "http.identity.integration_self.read" {
		descriptor.Auth = "integration-digest+current-facts"
		descriptor.Audit = "none"
	}
	switch operation {
	case "http.identity.admin_session.login":
		descriptor.Audit = "required-command+outbox"
	case "http.identity.admin_session.refresh":
		descriptor.Auth = "admin-refresh-cookie+csrf"
		descriptor.Audit = "required-command+outbox"
	case "http.identity.admin_self.read", "http.identity.admin_self.logout", "http.identity.admin_self.password.change", "http.identity.admin_self.mfa.enroll", "http.identity.admin_self.mfa.confirm", "http.identity.admin_self.mfa.step_up":
		descriptor.Auth = "jwt+current-admin-session+browser-csrf"
		descriptor.Audit = "required-command+outbox"
		if operation == "http.identity.admin_self.read" {
			descriptor.Auth = "jwt+current-admin-session"
			descriptor.Audit = "none"
		}
	}
	if err := g.registry.Add(descriptor); err != nil {
		panic(err)
	}
	operationContext := func(c *gin.Context) {
		c.Set(observability.RouteOperationContextKey, operation)
		c.Next()
	}
	handlers = append([]gin.HandlerFunc{operationContext}, handlers...)
	g.group.Handle(method, path, handlers...)
}

func containsString(values []string, candidate string) bool {
	for _, value := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func runtimeFunctionName(handler gin.HandlerFunc) string {
	value := reflect.ValueOf(handler)
	if !value.IsValid() {
		return ""
	}
	function := runtime.FuncForPC(value.Pointer())
	if function == nil {
		return ""
	}
	return function.Name()
}

func moduleOwner(handlerName, path string) string {
	switch {
	case strings.Contains(handlerName, "/internal/modules/features/knowledge.") || strings.Contains(handlerName, "/internal/modules/features/knowledge/"):
		return "feature.knowledge"
	case strings.Contains(handlerName, "/internal/transport/httpapi/"), strings.Contains(handlerName, "/internal/transport/httpapi."):
		return "core.platform-api"
	case strings.Contains(handlerName, "/internal/modules/core/identity/"):
		return "core.identity"
	case strings.Contains(handlerName, "/internal/modules/core/emaildelivery"), strings.Contains(handlerName, "emaildelivery."):
		return "core.email-delivery"
	case strings.Contains(handlerName, "/internal/modules/core/community/"):
		return "core.community"
	case strings.Contains(handlerName, "/internal/modules/core/academicterm.") || strings.Contains(handlerName, "/internal/modules/core/academicterm/"):
		return "core.academic-term"
	case strings.Contains(handlerName, "/internal/modules/core/moderation.") || strings.Contains(handlerName, "/internal/modules/core/moderation/"):
		return "core.moderation"
	case strings.Contains(handlerName, "/internal/modules/core/userstorage.") || strings.Contains(handlerName, "/internal/modules/core/userstorage/"):
		return "core.user-storage"
	case strings.Contains(handlerName, "/internal/modules/features/personalspace.") || strings.Contains(handlerName, "/internal/modules/features/personalspace/"):
		return "feature.personal-space"
	case strings.Contains(handlerName, "/internal/modules/features/richtext.") || strings.Contains(handlerName, "/internal/modules/features/richtext/"):
		return "feature.controlled-richtext-article"
	case strings.Contains(handlerName, "/internal/modules/features/mutualaid.") || strings.Contains(handlerName, "/internal/modules/features/mutualaid/"):
		return "feature.mutual-aid"
	case strings.Contains(handlerName, "/internal/modules/features/secondhand.") || strings.Contains(handlerName, "/internal/modules/features/secondhand/"):
		return "feature.secondhand"
	case strings.Contains(handlerName, "/internal/modules/features/schedule.") || strings.Contains(handlerName, "/internal/modules/features/schedule/"):
		return "feature.personal-schedule"
	case strings.Contains(handlerName, "/internal/modules/features/personaldocuments.") || strings.Contains(handlerName, "/internal/modules/features/personaldocuments/"):
		return "feature.personal-documents"
	case strings.Contains(handlerName, "/internal/modules/features/appearance/homepage.") || strings.Contains(handlerName, "/internal/modules/features/appearance/homepage/"), strings.Contains(handlerName, "/internal/modules/features/appearance/webtheme.") || strings.Contains(handlerName, "/internal/modules/features/appearance/webtheme/"):
		return "feature.appearance"
	case strings.Contains(handlerName, "/internal/platform/runtimeconfig.") || strings.Contains(handlerName, "/internal/platform/runtimeconfig/"):
		return "core.platform-api"
	case strings.Contains(handlerName, "/internal/operations/dbbackup.") || strings.Contains(handlerName, "/internal/operations/dbbackup/"):
		return "core.platform-api"
	case strings.Contains(handlerName, "/internal/platform/feature.") || strings.Contains(handlerName, "/internal/platform/feature/"):
		return "core.feature-registry"
	case strings.Contains(handlerName, "/internal/platform/reliability.") || strings.Contains(handlerName, "/internal/platform/reliability/"):
		return "core.reliability"
	case strings.Contains(handlerName, "/internal/plugin.") || strings.Contains(handlerName, "/internal/plugin/"):
		return "core.plugin-platform"
	case strings.Contains(handlerName, "/internal/modules/features/ai.") || strings.Contains(handlerName, "/internal/modules/features/ai/"):
		return "feature.ai-gateway"
	case strings.Contains(handlerName, "/internal/modules/features/webhook.") || strings.Contains(handlerName, "/internal/modules/features/webhook/"):
		return "feature.webhook"
	case strings.Contains(handlerName, "/internal/modules/features/mcp.") || strings.Contains(handlerName, "/internal/modules/features/mcp/"):
		return "feature.mcp"
	case strings.Contains(handlerName, "/internal/modules/features/message.") || strings.Contains(handlerName, "/internal/modules/features/message/"):
		return "feature.message"
	case strings.Contains(handlerName, "/internal/modules/features/platformlog.") || strings.Contains(handlerName, "/internal/modules/features/platformlog/"):
		return "feature.platform-log"
	case strings.Contains(handlerName, "/internal/modules/features/integration.") || strings.Contains(handlerName, "/internal/modules/features/integration/"):
		return "feature.integration-overview"
	default:
		panic(fmt.Sprintf("HTTP route %s has no module owner (handler %s)", path, handlerName))
	}
}

func routeDescriptorID(method, path string) string {
	value := strings.NewReplacer("/", ".", ":", "", "*", "wildcard", "-", "_").Replace(path)
	return "http." + strings.ToLower(method) + "." + strings.Trim(value, ".")
}

func routeFeature(path string) string {
	if strings.HasPrefix(path, "/api/v1/knowledge") || strings.HasPrefix(path, "/api/v1/admin/knowledge") || strings.HasPrefix(path, "/api/v1/integration/knowledge") {
		return "knowledge"
	}
	switch {
	case strings.HasPrefix(path, "/api/v1/spaces"), strings.HasPrefix(path, "/api/v1/space"), strings.HasPrefix(path, "/api/v1/u/"), strings.HasPrefix(path, "/api/v1/appearance/space-style-packs"):
		return "personal-space"
	case strings.HasPrefix(path, "/api/v1/richtext"):
		return "controlled-richtext-article"
	case strings.HasPrefix(path, "/api/v1/schedule"):
		return "personal-schedule"
	case strings.HasPrefix(path, "/api/v1/documents"):
		return "personal-documents"
	case strings.HasPrefix(path, "/api/v1/mutual-aid"):
		return "mutual-aid"
	case strings.HasPrefix(path, "/api/v1/secondhand"):
		return "secondhand"
	case strings.HasPrefix(path, "/api/v1/home"), strings.HasPrefix(path, "/api/v1/web-themes"):
		return "appearance"
	default:
		return ""
	}
}
