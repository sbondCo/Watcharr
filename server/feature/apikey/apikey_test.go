package apikey

import (
	"errors"
	"regexp"
	"testing"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/internal/testutil"
)

func TestService(t *testing.T) {
	db := testutil.SetupDB(t)
	s := NewService(db)
	alice := entity.User{Username: "alice", Password: "x"}
	bob := entity.User{Username: "bob", Password: "x"}
	if err := db.Create(&alice).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&bob).Error; err != nil {
		t.Fatal(err)
	}

	read := entity.APIKEY_SCOPE_WATCHED_READ | entity.APIKEY_SCOPE_TAG_READ
	if _, err := s.Create(alice.ID, "   ", read); !errors.Is(err, ErrNoName) {
		t.Fatalf("blank name: got %v, want ErrNoName", err)
	}
	if _, err := s.Create(alice.ID, "no scopes", 0); !errors.Is(err, ErrScopes) {
		t.Fatalf("no scopes: got %v, want ErrScopes", err)
	}
	// The next bit after the last real scope doesn't exist.
	unknown := (entity.APIKEY_SCOPES_VALID + 1)
	if _, err := s.Create(alice.ID, "unknown scope", read|unknown); !errors.Is(err, ErrScopes) {
		t.Fatalf("unknown scope: got %v, want ErrScopes", err)
	}

	k1, err := s.Create(alice.ID, " watch-mcp ", read)
	if err != nil {
		t.Fatal(err)
	}
	if k1.Name != "watch-mcp" || k1.Key == "" || k1.UserID != alice.ID || k1.Scopes != read {
		t.Fatalf("unexpected key: %+v", k1)
	}
	k2, err := s.Create(alice.ID, "other", entity.APIKEY_SCOPE_ALL)
	if err != nil {
		t.Fatal(err)
	}
	if k1.Key == k2.Key {
		t.Fatal("two keys got the same value")
	}

	keys, err := s.GetAll(alice.ID)
	if err != nil || len(keys) != 2 {
		t.Fatalf("alice keys: got %d (%v), want 2", len(keys), err)
	}
	keys, err = s.GetAll(bob.ID)
	if err != nil || len(keys) != 0 {
		t.Fatalf("bob keys: got %d (%v), want 0", len(keys), err)
	}

	// Bob can't delete Alice's key.
	if err := s.Delete(bob.ID, k1.ID); !errors.Is(err, ErrNotExist) {
		t.Fatalf("delete other user's key: got %v, want ErrNotExist", err)
	}
	if err := s.Delete(alice.ID, k1.ID); err != nil {
		t.Fatal(err)
	}
	keys, _ = s.GetAll(alice.ID)
	if len(keys) != 1 || keys[0].ID != k2.ID {
		t.Fatalf("after delete: got %+v, want only k2", keys)
	}
}

// Keys are wtr_ followed by 32 url safe random bytes.
func TestKeyFormat(t *testing.T) {
	db := testutil.SetupDB(t)
	s := NewService(db)
	alice := entity.User{Username: "alice", Password: "x"}
	if err := db.Create(&alice).Error; err != nil {
		t.Fatal(err)
	}
	k, err := s.Create(alice.ID, "mcp", entity.APIKEY_SCOPE_SEARCH)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^wtr_[A-Za-z0-9_-]{43}$`).MatchString(k.Key) {
		t.Fatalf("key %q isn't wtr_ followed by 32 url safe base64 bytes", k.Key)
	}
}

// All already includes everything, so other scopes aren't stored with it.
func TestAllScopeNormalised(t *testing.T) {
	db := testutil.SetupDB(t)
	s := NewService(db)
	alice := entity.User{Username: "alice", Password: "x"}
	if err := db.Create(&alice).Error; err != nil {
		t.Fatal(err)
	}
	k, err := s.Create(alice.ID, "all", entity.APIKEY_SCOPE_ALL|entity.APIKEY_SCOPE_SEARCH)
	if err != nil {
		t.Fatal(err)
	}
	if k.Scopes != entity.APIKEY_SCOPE_ALL {
		t.Fatalf("scopes = %d, want only All (%d)", k.Scopes, entity.APIKEY_SCOPE_ALL)
	}
}
