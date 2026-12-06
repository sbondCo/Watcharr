package authmiddleware

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/feature/auth/permission"
	"github.com/sbondCo/Watcharr/router"
	"gorm.io/gorm"
)

// Prefix of an API key in the `Authorization` header (`ApiKey <key>`).
// User tokens are sent without a prefix, so this tells the two apart.
const ApiKeyPrefix = "ApiKey "

// Error messages returned for api key requests, so integrations
// can tell why a key was rejected.
const (
	ErrMsgApiKeyInvalid    = "invalid api key"
	ErrMsgApiKeyDisabled   = "api keys are disabled for this account"
	ErrMsgApiKeyNotAllowed = "api key not allowed on this route"
)

// How often a key's last used date is updated.
const lastUsedInterval = time.Minute

// Context key holding the scopes of the api key used on a request.
// Not set when a user token was used.
const apiKeyScopesKey = "apiKeyScopes"

// Auth middleware for routes that api keys can use.
// Accepts an api key with `scope` (sent as `ApiKey <key>` in the
// `Authorization` header), or a user token like AuthRequired.
// `scope` is what the key needs to be allowed to do to use the route.
func ApiKeyOrAuthRequired(cfg *config.ServerConfig, db *gorm.DB, scope entity.ApiKeyScope) gin.HandlerFunc {
	authRequired := AuthRequired(cfg)
	return func(c *gin.Context) {
		key, isApiKey := strings.CutPrefix(c.GetHeader("Authorization"), ApiKeyPrefix)
		if !isApiKey {
			authRequired(c)
			return
		}
		apiKeyAuth(c, db, key, scope)
	}
}

// Authenticate the request with the api key in `key`, which must have `scope`.
func apiKeyAuth(c *gin.Context, db *gorm.DB, key string, scope entity.ApiKeyScope) {
	if key == "" {
		slog.Warn("apiKeyAuth: Returning 401, empty api key")
		c.AbortWithStatusJSON(http.StatusUnauthorized, router.ErrorResponse{Error: ErrMsgApiKeyInvalid})
		return
	}
	var found struct {
		ID          uint
		Scopes      entity.ApiKeyScope
		LastUsedAt  *time.Time
		UserID      uint
		Type        entity.UserType
		Permissions int
	}
	res := db.
		Model(&entity.ApiKey{}).
		Select("api_keys.id, api_keys.scopes, api_keys.last_used_at, api_keys.user_id, users.type, users.permissions").
		Joins("JOIN users ON users.id = api_keys.user_id AND users.deleted_at IS NULL").
		Where("api_keys.key = ?", key).
		Limit(1).
		Find(&found)
	if res.Error != nil {
		slog.Error("apiKeyAuth: Failed to look up api key!", "error", res.Error)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	if res.RowsAffected == 0 {
		slog.Warn("apiKeyAuth: Returning 401, api key not found")
		c.AbortWithStatusJSON(http.StatusUnauthorized, router.ErrorResponse{Error: ErrMsgApiKeyInvalid})
		return
	}
	// Checked on every request, so an admin taking away the permission
	// stops the user's keys working straight away (without deleting them).
	if !permission.Has(found.Permissions, entity.PERM_API_KEYS) {
		slog.Warn("apiKeyAuth: Returning 403, user doesn't have api key permission",
			"user_id", found.UserID)
		c.AbortWithStatusJSON(http.StatusForbidden, router.ErrorResponse{Error: ErrMsgApiKeyDisabled})
		return
	}
	// A zero scope (a mistake in the route registration) allows no keys.
	if scope == 0 || !found.Scopes.Has(scope) {
		slog.Warn("apiKeyAuth: Returning 403, api key not allowed on route",
			"route", c.Request.Method+" "+c.FullPath(), "user_id", found.UserID,
			"key_scopes", found.Scopes, "route_scope", scope)
		c.AbortWithStatusJSON(http.StatusForbidden, router.ErrorResponse{Error: ErrMsgApiKeyNotAllowed})
		return
	}
	// Record when the key was last used. Only every lastUsedInterval,
	// so a busy app doesn't write to the database on every request.
	// Failing to record it shouldn't fail the request, so only log the error.
	if found.LastUsedAt == nil || time.Since(*found.LastUsedAt) > lastUsedInterval {
		err := db.
			Model(&entity.ApiKey{}).
			Where("id = ?", found.ID).
			UpdateColumn("last_used_at", time.Now()).
			Error
		if err != nil {
			slog.Error("apiKeyAuth: Failed to update key last used date!",
				"api_key_id", found.ID, "error", err)
		}
	}
	slog.Debug("apiKeyAuth: Api key is valid", "user_id", found.UserID, "route", c.FullPath())
	c.Set("userId", found.UserID)
	c.Set("userType", found.Type)
	c.Set(apiKeyScopesKey, found.Scopes)
	c.Next()
}

// If the request may use `scope`. Always true for user tokens.
// For routes that return extra data some keys shouldn't see,
// eg search includes watched list data, which needs WATCHED_READ.
func ApiKeyAllows(c *gin.Context, scope entity.ApiKeyScope) bool {
	scopes, isApiKey := c.Get(apiKeyScopesKey)
	if !isApiKey {
		return true
	}
	return scopes.(entity.ApiKeyScope).Has(scope)
}
