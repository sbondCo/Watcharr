package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/feature/activity"
	"github.com/sbondCo/Watcharr/feature/apikey"
	"github.com/sbondCo/Watcharr/feature/arr"
	"github.com/sbondCo/Watcharr/feature/auth"
	"github.com/sbondCo/Watcharr/feature/auth/authmiddleware"
	"github.com/sbondCo/Watcharr/feature/content"
	"github.com/sbondCo/Watcharr/feature/discover"
	"github.com/sbondCo/Watcharr/feature/feature"
	"github.com/sbondCo/Watcharr/feature/follow"
	"github.com/sbondCo/Watcharr/feature/game"
	"github.com/sbondCo/Watcharr/feature/img"
	"github.com/sbondCo/Watcharr/feature/imprt"
	"github.com/sbondCo/Watcharr/feature/jellyfin"
	"github.com/sbondCo/Watcharr/feature/job"
	"github.com/sbondCo/Watcharr/feature/plex"
	"github.com/sbondCo/Watcharr/feature/profile"
	"github.com/sbondCo/Watcharr/feature/search"
	"github.com/sbondCo/Watcharr/feature/server"
	"github.com/sbondCo/Watcharr/feature/setup"
	"github.com/sbondCo/Watcharr/feature/tag"
	"github.com/sbondCo/Watcharr/feature/task"
	"github.com/sbondCo/Watcharr/feature/user"
	"github.com/sbondCo/Watcharr/feature/user/services"
	"github.com/sbondCo/Watcharr/feature/watched"
	"github.com/sbondCo/Watcharr/feature/watched/episode"
	"github.com/sbondCo/Watcharr/feature/watched/season"
	"github.com/sbondCo/Watcharr/internal/testutil"
	"github.com/sbondCo/Watcharr/router"
)

// The only routes api keys can use. Adding a route here should be a
// deliberate choice, using ApiKeyOrAuthRequired with the scope it needs.
var apiKeyRoutes = map[string]bool{
	"GET /api/watched":  true,
	"POST /api/watched": true,
	"GET /api/tag":      true,
	"GET /api/tag/:id":  true,
	"GET /api/search":   true,
}

// Routes that don't need auth at all (logging in, first time setup,
// webhooks that check their own secret and images).
var publicRoutes = map[string]bool{
	"GET /api/auth/available":          true,
	"POST /api/auth/":                  true,
	"POST /api/auth/register":          true,
	"POST /api/auth/jellyfin":          true,
	"POST /api/auth/plex":              true,
	"POST /api/auth/proxy":             true,
	"POST /api/setup/create_admin":     true,
	"POST /api/jellyfin/webhook/:uuid": true,
	"GET /api/img/*filepath":           true,
	"HEAD /api/img/*filepath":          true,
}

// Register every router like main does, with no services. Only the
// auth middleware runs in these tests (it rejects before a handler
// is reached), so the services are never used.
func setupAllRoutes(t *testing.T) (*gin.Engine, []gin.RouteInfo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db := testutil.SetupDB(t)
	cfg := &config.ServerConfig{JWT_SECRET: "test-secret"}

	e := gin.New()
	// Allowed routes reach their handler, which panics without services.
	e.Use(gin.Recovery())
	br := router.NewBaseRouter(db, e.Group("/api"), cfg)

	// Keep in sync with main.
	auth.NewRouter(br, nil, nil).AddRoutes()
	content.NewRouter(br, nil, nil, nil).AddRoutes()
	watched.NewRouter(br, nil).AddRoutes()
	season.NewRouter(br, nil).AddRoutes()
	episode.NewRouter(br, nil).AddRoutes()
	activity.NewRouter(br).AddRoutes()
	profile.NewRouter(br, nil).AddRoutes()
	jellyfin.NewRouter(br, nil, nil, nil).AddRoutes()
	plex.NewRouter(br, nil).AddRoutes()
	user.NewRouter(br, nil, nil).AddRoutes()
	services.NewRouter(br, nil).AddRoutes()
	follow.NewRouter(br, nil).AddRoutes()
	imprt.NewRouter(br, nil, nil).AddRoutes()
	server.NewRouter(br, nil, nil, nil).AddRoutes()
	feature.NewRouter(br, nil).AddRoutes()
	arr.NewRouter(br, nil).AddRoutes()
	job.NewRouter(br).AddRoutes()
	task.NewRouter(br).AddRoutes()
	tag.NewRouter(br, nil).AddRoutes()
	apikey.NewRouter(br, nil).AddRoutes()
	game.NewRouter(br, nil, nil).AddRoutes()
	search.NewRouter(br, nil, nil).AddRoutes()
	discover.NewRouter(br, nil, nil).AddRoutes()
	img.NewRouter(br).AddRoutes()
	setup.NewRouter(br, nil).AddRoutes()

	// An admin, so a key isn't rejected for missing permissions.
	u := entity.User{Username: "admin", Password: "x", Permissions: entity.PERM_ADMIN}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	k := entity.ApiKey{
		UserID: u.ID,
		Name:   "all",
		Key:    "all-key",
		Scopes: entity.APIKEY_SCOPE_ALL,
	}
	if err := db.Create(&k).Error; err != nil {
		t.Fatalf("failed to create api key: %v", err)
	}
	return e, e.Routes()
}

var pathParam = regexp.MustCompile(`[:*][^/]+`)

func requestRoute(e *gin.Engine, r gin.RouteInfo, authz string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(r.Method, pathParam.ReplaceAllString(r.Path, "1"), nil)
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

// Every route that isn't public needs auth.
func TestRoutesRequireAuth(t *testing.T) {
	e, routes := setupAllRoutes(t)
	for _, r := range routes {
		name := r.Method + " " + r.Path
		if publicRoutes[name] {
			continue
		}
		if rec := requestRoute(e, r, ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s without auth: got %d, want 401", name, rec.Code)
		}
	}
}

// A key with every scope can only use apiKeyRoutes.
func TestRoutesApiKeyAllowlist(t *testing.T) {
	e, routes := setupAllRoutes(t)
	for _, r := range routes {
		name := r.Method + " " + r.Path
		if publicRoutes[name] {
			continue
		}
		rec := requestRoute(e, r, authmiddleware.ApiKeyPrefix+"all-key")
		if apiKeyRoutes[name] {
			if rec.Code == http.StatusUnauthorized || rec.Code == http.StatusForbidden {
				t.Errorf("%s with all key: got %d, want it allowed", name, rec.Code)
			}
		} else if rec.Code != http.StatusForbidden {
			t.Errorf("%s with all key: got %d, want 403", name, rec.Code)
		}
	}
}
