package authmiddleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/internal/testutil"
	"gorm.io/gorm"
)

const testJWTSecret = "test-secret"

const (
	scopeAll         = entity.APIKEY_SCOPE_ALL
	scopeWatchedRead = entity.APIKEY_SCOPE_WATCHED_READ
	scopeWatchedAdd  = entity.APIKEY_SCOPE_WATCHED_ADD
	scopeTagRead     = entity.APIKEY_SCOPE_TAG_READ
	scopeSearch      = entity.APIKEY_SCOPE_SEARCH
)

// Build an engine with routes registered the same way as the real
// routers, responding with the user id the middleware set.
func setupApiKeyEngine(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := testutil.SetupDB(t)
	cfg := &config.ServerConfig{JWT_SECRET: testJWTSecret}

	e := gin.New()
	api := e.Group("/api")
	ok := func(c *gin.Context) {
		c.String(http.StatusOK, "%d", c.MustGet("userId").(uint))
	}
	auth := AuthRequired(cfg)
	allow := func(s entity.ApiKeyScope) gin.HandlerFunc {
		return ApiKeyOrAuthRequired(cfg, db, s)
	}

	w := api.Group("/watched")
	w.GET("", allow(scopeWatchedRead), ok)
	w.POST("", allow(scopeWatchedAdd), ok)
	w.PUT(":id", auth, ok)
	tg := api.Group("/tag")
	tg.GET("", allow(scopeTagRead), ok)
	tg.GET(":id", allow(scopeTagRead), ok)
	tg.DELETE(":id", auth, ok)
	api.Group("/search").GET("", allow(scopeSearch), ok)
	// Responds with if the request may see watched list data,
	// like search does before adding it to results.
	api.GET("/search-watched", allow(scopeSearch), func(c *gin.Context) {
		c.String(http.StatusOK, "%v", ApiKeyAllows(c, scopeWatchedRead))
	})
	// Registered with no scope by mistake, keys shouldn't get in.
	api.GET("/zero-scope", allow(0), ok)
	api.Group("/apikey").Use(auth).POST("", ok)
	return e, db
}

// Create a user, with the api key permission if `canUseKeys`.
func createUser(t *testing.T, db *gorm.DB, name string, canUseKeys bool) entity.User {
	t.Helper()
	perms := entity.PERM_NONE
	if canUseKeys {
		perms |= entity.PERM_API_KEYS
	}
	u := entity.User{Username: name, Password: "x", Permissions: perms}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	return u
}

func createKey(t *testing.T, db *gorm.DB, userId uint, key string, scopes entity.ApiKeyScope) {
	t.Helper()
	k := entity.ApiKey{UserID: userId, Name: "test", Key: key, Scopes: scopes}
	if err := db.Create(&k).Error; err != nil {
		t.Fatalf("failed to create api key: %v", err)
	}
}

func setPermissions(t *testing.T, db *gorm.DB, userId uint, perms int) {
	t.Helper()
	err := db.Model(&entity.User{}).Where("id = ?", userId).Update("permissions", perms).Error
	if err != nil {
		t.Fatalf("failed to set permissions: %v", err)
	}
}

func signToken(t *testing.T, userId uint) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, entity.TokenClaims{
		UserID: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}
	return tok
}

// Headers for a request authenticated with api key `k`.
func withKey(k string) map[string]string {
	return map[string]string{"Authorization": ApiKeyPrefix + k}
}

func doReq(e *gin.Engine, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

// The `error` message in a response body, or "" if there isn't one.
func errMsg(rec *httptest.ResponseRecorder) string {
	var body struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return body.Error
}

func TestApiKeyAuth(t *testing.T) {
	e, db := setupApiKeyEngine(t)
	alice := createUser(t, db, "alice", true)
	bob := createUser(t, db, "bob", true)
	noPerm := createUser(t, db, "noperm", false)
	createKey(t, db, alice.ID, "alice-read", scopeWatchedRead)
	createKey(t, db, alice.ID, "alice-add", scopeWatchedAdd)
	createKey(t, db, alice.ID, "alice-tag", scopeTagRead)
	createKey(t, db, alice.ID, "alice-search", scopeSearch)
	// What watch-mcp would use: one key, several cells of the grid.
	createKey(t, db, alice.ID, "alice-mcp", scopeWatchedRead|scopeWatchedAdd|scopeTagRead|scopeSearch)
	createKey(t, db, alice.ID, "alice-all", scopeAll)
	createKey(t, db, bob.ID, "bob-read", scopeWatchedRead)
	createKey(t, db, noPerm.ID, "noperm-key", scopeAll)
	// Admins have every permission without the PERM_API_KEYS bit set.
	admin := entity.User{Username: "admin", Password: "x", Permissions: entity.PERM_ADMIN}
	if err := db.Create(&admin).Error; err != nil {
		t.Fatalf("failed to create admin: %v", err)
	}
	createKey(t, db, admin.ID, "admin-key", scopeWatchedRead)

	deleted := createUser(t, db, "deleted", true)
	createKey(t, db, deleted.ID, "deleted-key", scopeAll)
	if err := db.Delete(&deleted).Error; err != nil {
		t.Fatalf("failed to soft delete user: %v", err)
	}

	tests := []struct {
		name     string
		method   string
		path     string
		headers  map[string]string
		wantCode int
		wantBody string
		wantErr  string
	}{
		// Each scope only allows its own routes.
		{"watched read: reads watched", "GET", "/api/watched", withKey("alice-read"), 200, "1", ""},
		{"watched read: reads watched page", "GET", "/api/watched?page=1", withKey("alice-read"), 200, "1", ""},
		{"watched read: can't add", "POST", "/api/watched", withKey("alice-read"), 403, "", ErrMsgApiKeyNotAllowed},
		{"watched read: can't read tags", "GET", "/api/tag", withKey("alice-read"), 403, "", ErrMsgApiKeyNotAllowed},
		{"watched read: can't search", "GET", "/api/search", withKey("alice-read"), 403, "", ErrMsgApiKeyNotAllowed},
		{"watched add: adds", "POST", "/api/watched", withKey("alice-add"), 200, "1", ""},
		{"watched add: can't read", "GET", "/api/watched", withKey("alice-add"), 403, "", ErrMsgApiKeyNotAllowed},
		{"tag read: reads tags", "GET", "/api/tag", withKey("alice-tag"), 200, "1", ""},
		{"tag read: reads one tag", "GET", "/api/tag/1", withKey("alice-tag"), 200, "1", ""},
		{"tag read: can't read watched", "GET", "/api/watched", withKey("alice-tag"), 403, "", ErrMsgApiKeyNotAllowed},
		{"search: searches", "GET", "/api/search", withKey("alice-search"), 200, "1", ""},
		{"search: can't read watched", "GET", "/api/watched", withKey("alice-search"), 403, "", ErrMsgApiKeyNotAllowed},
		// One key with several scopes.
		{"multi: reads watched", "GET", "/api/watched", withKey("alice-mcp"), 200, "1", ""},
		{"multi: adds", "POST", "/api/watched", withKey("alice-mcp"), 200, "1", ""},
		{"multi: reads tags", "GET", "/api/tag", withKey("alice-mcp"), 200, "1", ""},
		{"multi: searches", "GET", "/api/search", withKey("alice-mcp"), 200, "1", ""},
		// All allows every route that accepts keys...
		{"all: reads watched", "GET", "/api/watched", withKey("alice-all"), 200, "1", ""},
		{"all: adds", "POST", "/api/watched", withKey("alice-all"), 200, "1", ""},
		{"all: reads tags", "GET", "/api/tag", withKey("alice-all"), 200, "1", ""},
		{"all: searches", "GET", "/api/search", withKey("alice-all"), 200, "1", ""},
		{"key is tied to its own user", "GET", "/api/watched", withKey("bob-read"), 200, "2", ""},
		// ...but routes without ApiKeyOrAuthRequired reject every key.
		{"all: can't update", "PUT", "/api/watched/1", withKey("alice-all"), 403, "", ErrMsgApiKeyNotAllowed},
		{"all: can't delete tag", "DELETE", "/api/tag/1", withKey("alice-all"), 403, "", ErrMsgApiKeyNotAllowed},
		{"all: can't use a route registered with no scope", "GET", "/api/zero-scope", withKey("alice-all"), 403, "", ErrMsgApiKeyNotAllowed},
		{"all: can't make keys", "POST", "/api/apikey", withKey("alice-all"), 403, "", ErrMsgApiKeyNotAllowed},
		// Search only includes watched list data if the key can read it.
		{"search only: no watched data", "GET", "/api/search-watched", withKey("alice-search"), 200, "false", ""},
		{"search and watched read: watched data", "GET", "/api/search-watched", withKey("alice-mcp"), 200, "true", ""},
		{"all: watched data", "GET", "/api/search-watched", withKey("alice-all"), 200, "true", ""},
		{"user token: watched data", "GET", "/api/search-watched", map[string]string{"Authorization": signToken(t, alice.ID)}, 200, "true", ""},
		// Permission
		{"user without permission", "GET", "/api/watched", withKey("noperm-key"), 403, "", ErrMsgApiKeyDisabled},
		{"admin without the permission bit", "GET", "/api/watched", withKey("admin-key"), 200, "4", ""},
		// Invalid keys
		{"unknown key", "GET", "/api/watched", withKey("nope"), 401, "", ErrMsgApiKeyInvalid},
		{"empty key", "GET", "/api/watched", withKey(""), 401, "", ErrMsgApiKeyInvalid},
		{"key of deleted user", "GET", "/api/watched", withKey("deleted-key"), 401, "", ErrMsgApiKeyInvalid},
		{"key without prefix", "GET", "/api/watched", map[string]string{"Authorization": "alice-read"}, 401, "", ""},
		{"lower case prefix", "GET", "/api/watched", map[string]string{"Authorization": "apikey alice-read"}, 401, "", ""},
		{"key in another header", "GET", "/api/watched", map[string]string{"X-Api-Key": "alice-read"}, 401, "", ""},
		{"user token with key prefix", "GET", "/api/watched", withKey(signToken(t, alice.ID)), 401, "", ErrMsgApiKeyInvalid},
		{"no auth", "GET", "/api/watched", nil, 401, "", ""},
		// User tokens are unaffected.
		{"user token reads", "GET", "/api/watched", map[string]string{"Authorization": signToken(t, alice.ID)}, 200, "1", ""},
		{"user token updates", "PUT", "/api/watched/1", map[string]string{"Authorization": signToken(t, alice.ID)}, 200, "1", ""},
		{"user token without key permission", "GET", "/api/watched", map[string]string{"Authorization": signToken(t, noPerm.ID)}, 200, "3", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doReq(e, tt.method, tt.path, tt.headers)
			if rec.Code != tt.wantCode {
				t.Fatalf("got status %d, want %d", rec.Code, tt.wantCode)
			}
			if tt.wantBody != "" && rec.Body.String() != tt.wantBody {
				t.Fatalf("got body %q, want %q", rec.Body.String(), tt.wantBody)
			}
			if tt.wantErr != "" && errMsg(rec) != tt.wantErr {
				t.Fatalf("got error %q, want %q", errMsg(rec), tt.wantErr)
			}
		})
	}
}

// Taking away the permission stops the user's keys, giving it back restores them.
func TestApiKeyPermissionRevoked(t *testing.T) {
	e, db := setupApiKeyEngine(t)
	alice := createUser(t, db, "alice", true)
	createKey(t, db, alice.ID, "alice-key", scopeWatchedRead)

	if rec := doReq(e, "GET", "/api/watched", withKey("alice-key")); rec.Code != 200 {
		t.Fatalf("before revoke: got status %d, want 200", rec.Code)
	}

	setPermissions(t, db, alice.ID, entity.PERM_NONE)
	rec := doReq(e, "GET", "/api/watched", withKey("alice-key"))
	if rec.Code != 403 || errMsg(rec) != ErrMsgApiKeyDisabled {
		t.Fatalf("after revoke: got %d %q, want 403 %q", rec.Code, errMsg(rec), ErrMsgApiKeyDisabled)
	}
	var count int64
	db.Model(&entity.ApiKey{}).Where("user_id = ?", alice.ID).Count(&count)
	if count != 1 {
		t.Fatalf("after revoke: key count %d, want 1 (keys must not be deleted)", count)
	}

	setPermissions(t, db, alice.ID, entity.PERM_NONE|entity.PERM_API_KEYS)
	if rec := doReq(e, "GET", "/api/watched", withKey("alice-key")); rec.Code != 200 {
		t.Fatalf("after re-grant: got status %d, want 200", rec.Code)
	}

	// Admins have every permission.
	setPermissions(t, db, alice.ID, entity.PERM_NONE|entity.PERM_ADMIN)
	if rec := doReq(e, "GET", "/api/watched", withKey("alice-key")); rec.Code != 200 {
		t.Fatalf("as admin: got status %d, want 200", rec.Code)
	}
}

func TestApiKeyLastUsed(t *testing.T) {
	e, db := setupApiKeyEngine(t)
	alice := createUser(t, db, "alice", true)
	createKey(t, db, alice.ID, "used-key", scopeWatchedRead)
	createKey(t, db, alice.ID, "unused-key", scopeWatchedRead)
	createKey(t, db, alice.ID, "denied-key", scopeWatchedRead)

	lastUsed := func(key string) *time.Time {
		var k entity.ApiKey
		if err := db.Where("key = ?", key).Take(&k).Error; err != nil {
			t.Fatalf("failed to get key: %v", err)
		}
		return k.LastUsedAt
	}

	before := time.Now().Add(-time.Second)
	if rec := doReq(e, "GET", "/api/watched", withKey("used-key")); rec.Code != 200 {
		t.Fatalf("got status %d, want 200", rec.Code)
	}
	// A request the key isn't allowed to make doesn't count as a use.
	if rec := doReq(e, "POST", "/api/watched", withKey("denied-key")); rec.Code != 403 {
		t.Fatalf("got status %d, want 403", rec.Code)
	}

	if lu := lastUsed("used-key"); lu == nil || lu.Before(before) {
		t.Fatalf("used key last used = %v, want a time after %v", lu, before)
	}
	if lu := lastUsed("unused-key"); lu != nil {
		t.Fatalf("unused key last used = %v, want nil", lu)
	}
	if lu := lastUsed("denied-key"); lu != nil {
		t.Fatalf("denied key last used = %v, want nil", lu)
	}

	// Only updated once lastUsedInterval has passed, to save writes.
	setLastUsed := func(key string, at time.Time) {
		err := db.Model(&entity.ApiKey{}).
			Where("key = ?", key).
			Update("last_used_at", at).Error
		if err != nil {
			t.Fatalf("failed to set last used: %v", err)
		}
	}
	recent := time.Now().Add(-lastUsedInterval / 2).Round(time.Second)
	setLastUsed("used-key", recent)
	doReq(e, "GET", "/api/watched", withKey("used-key"))
	if lu := lastUsed("used-key"); lu == nil || !lu.Equal(recent) {
		t.Fatalf("recently used key last used = %v, want unchanged %v", lu, recent)
	}
	old := time.Now().Add(-lastUsedInterval * 2)
	setLastUsed("used-key", old)
	doReq(e, "GET", "/api/watched", withKey("used-key"))
	if lu := lastUsed("used-key"); lu == nil || !lu.After(old.Add(lastUsedInterval)) {
		t.Fatalf("key used a while ago last used = %v, want updated to now", lu)
	}
}
