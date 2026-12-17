package openlibrary

import (
	"testing"
)

func Test_keyToOLID(t *testing.T) {
	testSet := map[string]string{
		"/works/OL45804W":   "OL45804W",
		"/authors/OL34184A": "OL34184A",
	}

	for key, exp := range testSet {
		id := keyToOLID(key)
		if id != exp {
			t.Errorf("key '%v' didn't become '%v' as expected, is '%v'", key, exp, id)
		}
	}
}
