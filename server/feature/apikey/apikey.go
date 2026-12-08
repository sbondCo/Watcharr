// Manage a user's API keys.
// Checking a key on a request is done in authmiddleware.
package apikey

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"strings"

	"github.com/sbondCo/Watcharr/database/entity"
	"gorm.io/gorm"
)

var (
	// Key doesn't exist, or belongs to another user.
	ErrNotExist = errors.New("api key does not exist")
	ErrNoName   = errors.New("api key name is required")
	ErrScopes   = errors.New("api key needs at least one valid scope")
)

// Generate a new key: APIKEY_PREFIX followed by 32 random bytes,
// base64 encoded so it is safe to put in urls and headers.
func generateKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return entity.APIKEY_PREFIX + base64.RawURLEncoding.EncodeToString(b), nil
}

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db}
}

// Get all of a user's API keys.
func (s *Service) GetAll(userId uint) ([]entity.ApiKey, error) {
	keys := []entity.ApiKey{}
	res := s.db.Where("user_id = ?", userId).Order("id").Find(&keys)
	if res.Error != nil {
		slog.Error("apikey GetAll: Failed to get keys from database",
			"user_id", userId, "error", res.Error)
		return keys, errors.New("failed getting api keys")
	}
	return keys, nil
}

// Create a new API key for a user.
func (s *Service) Create(userId uint, name string, scopes entity.ApiKeyScope) (entity.ApiKey, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return entity.ApiKey{}, ErrNoName
	}
	// Must have at least one scope, and only scopes that exist.
	if scopes == 0 || scopes&^entity.APIKEY_SCOPES_VALID != 0 {
		return entity.ApiKey{}, ErrScopes
	}
	// All already includes every other scope.
	if scopes&entity.APIKEY_SCOPE_ALL != 0 {
		scopes = entity.APIKEY_SCOPE_ALL
	}
	key, err := generateKey()
	if err != nil {
		slog.Error("apikey Create: Failed to generate key!", "error", err)
		return entity.ApiKey{}, errors.New("failed to generate api key")
	}
	apiKey := entity.ApiKey{UserID: userId, Name: name, Key: key, Scopes: scopes}
	if res := s.db.Create(&apiKey); res.Error != nil {
		slog.Error("apikey Create: Failed to insert key into database!",
			"user_id", userId, "error", res.Error)
		return entity.ApiKey{}, errors.New("failed to create api key")
	}
	return apiKey, nil
}

// Delete one of a user's API keys.
func (s *Service) Delete(userId uint, id uint) error {
	res := s.db.Where("id = ? AND user_id = ?", id, userId).Delete(&entity.ApiKey{})
	if res.Error != nil {
		slog.Error("apikey Delete: Failed to delete key from database!",
			"user_id", userId, "id", id, "error", res.Error)
		return errors.New("failed to delete api key")
	}
	if res.RowsAffected == 0 {
		return ErrNotExist
	}
	return nil
}
