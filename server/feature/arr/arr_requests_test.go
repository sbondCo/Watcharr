package arr

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/config/cfgmodel"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/internal/testutil"
)

// When content has been removed from radarr/sonarr (404), the request
// pointing at it should be deleted, so the content can be requested again.
// Requests that never reached radarr/sonarr must be kept.
func TestRequestInfo_RemovesRequestForRemovedContent(t *testing.T) {
	testutil.SetupLogging()

	// Fake radarr/sonarr that has no content at all.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"NotFound"}`))
	}))
	defer srv.Close()

	cfg := &config.ServerConfig{
		RADARR: []cfgmodel.RadarrSettings{{ArrSettings: cfgmodel.ArrSettings{Name: "radarr", Host: srv.URL, Key: "key"}}},
		SONARR: []cfgmodel.SonarrSettings{{ArrSettings: cfgmodel.ArrSettings{Name: "sonarr", Host: srv.URL, Key: "key"}}},
	}

	tests := []struct {
		status      entity.ArrRequestStatus
		wantDeleted bool
	}{
		{entity.ARR_REQUEST_APPROVED, true},
		{entity.ARR_REQUEST_AUTO_APPROVED, true},
		{entity.ARR_REQUEST_FOUND, true},
		{entity.ARR_REQUEST_PENDING, false},
		{entity.ARR_REQUEST_DENIED, false},
	}

	for _, arrType := range []string{"radarr", "sonarr"} {
		for _, tt := range tests {
			t.Run(arrType+"/"+string(tt.status), func(t *testing.T) {
				db := testutil.SetupDB(t)

				user := entity.User{Username: "u", Password: "p"}
				if err := db.Create(&user).Error; err != nil {
					t.Fatalf("failed to create user: %v", err)
				}
				contentType := entity.MOVIE
				if arrType == "sonarr" {
					contentType = entity.SHOW
				}
				content := entity.Content{TmdbID: 1, Type: contentType}
				if err := db.Create(&content).Error; err != nil {
					t.Fatalf("failed to create content: %v", err)
				}
				req := entity.ArrRequest{UserID: user.ID, ContentID: &content.ID, ServerName: arrType, ArrID: 5, Status: tt.status}
				if err := db.Create(&req).Error; err != nil {
					t.Fatalf("failed to create request: %v", err)
				}

				var err error
				if arrType == "radarr" {
					_, err = getRadarrRequestInfo(cfg, db, req.ID)
				} else {
					_, err = getSonarrRequestInfo(cfg, db, req.ID)
				}
				if err == nil {
					t.Fatalf("expected an error for removed content")
				}

				var count int64
				db.Model(&entity.ArrRequest{}).Where("id = ?", req.ID).Count(&count)
				if tt.wantDeleted && count != 0 {
					t.Fatalf("request with status %s was not deleted (err: %v)", tt.status, err)
				}
				if !tt.wantDeleted && count != 1 {
					t.Fatalf("request with status %s was deleted, want kept", tt.status)
				}
				if tt.wantDeleted && err.Error() != "request deleted" {
					t.Fatalf("err = %q, want %q", err.Error(), "request deleted")
				}
			})
		}
	}
}
