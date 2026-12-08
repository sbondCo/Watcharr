package entity

import (
	"time"

	"github.com/sbondCo/Watcharr/database/dbmodel"
)

// What an api key is allowed to do. A key can have more than one.
// iota auto increments, so add new scopes to the bottom
// to not change the values of existing ones.
type ApiKeyScope int

const (
	// Every scope, including ones added in the future
	// (like PERM_ADMIN for user permissions).
	APIKEY_SCOPE_ALL ApiKeyScope = 1 << iota
	// Read the watched list (including filtering it by tag).
	APIKEY_SCOPE_WATCHED_READ
	// Add items to the watched list.
	APIKEY_SCOPE_WATCHED_ADD
	// Read tags.
	APIKEY_SCOPE_TAG_READ
	// Search for content.
	APIKEY_SCOPE_SEARCH
)

// Every scope that exists, for validating requests.
const APIKEY_SCOPES_VALID = APIKEY_SCOPE_ALL |
	APIKEY_SCOPE_WATCHED_READ |
	APIKEY_SCOPE_WATCHED_ADD |
	APIKEY_SCOPE_TAG_READ |
	APIKEY_SCOPE_SEARCH

// If `scopes` includes `required`.
func (scopes ApiKeyScope) Has(required ApiKeyScope) bool {
	if scopes&APIKEY_SCOPE_ALL == APIKEY_SCOPE_ALL {
		return true
	}
	return scopes&required == required
}

// Start of every api key, so they are easy to recognise
// (by people and by secret scanners).
const APIKEY_PREFIX = "wtr_"

// An API key a user created so another app can use their account.
// Sent in the `Authorization` header as `ApiKey <key>` and only
// accepted on routes that allow one of the key's scopes.
type ApiKey struct {
	dbmodel.GormModelNoDel
	// ID of the user that owns this key.
	UserID uint `json:"-" gorm:"not null;index"`
	User   User `json:"-"`
	// Name the user gave the key, to remember what it is used for.
	Name string `json:"name" gorm:"not null"`
	// The generated key.
	Key string `json:"key" gorm:"not null;uniqueIndex"`
	// What the key is allowed to do (ApiKeyScope flags).
	Scopes ApiKeyScope `json:"scopes" gorm:"not null;default:0"`
	// When the key was last used on a request (nil if never).
	LastUsedAt *time.Time `json:"lastUsedAt"`
}
