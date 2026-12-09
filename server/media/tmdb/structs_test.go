package tmdb

import (
	"encoding/json"
	"testing"

	"github.com/sbondCo/Watcharr/domain"
)

func TestDetailsAsMedia_PrefersRecommendations(t *testing.T) {
	tests := []struct {
		name string
		json string
		want []int
	}{
		{
			"recommendations used when present",
			`{"recommendations":{"results":[{"id":1},{"id":2}]},"similar":{"results":[{"id":3}]}}`,
			[]int{1, 2},
		},
		{
			"similar used when no recommendations",
			`{"recommendations":{"results":[]},"similar":{"results":[{"id":3}]}}`,
			[]int{3},
		},
		{
			"empty when neither",
			`{}`,
			nil,
		},
	}
	for _, tt := range tests {
		var movie MovieDetails
		if err := json.Unmarshal([]byte(tt.json), &movie); err != nil {
			t.Fatal(err)
		}
		var show ShowDetails
		if err := json.Unmarshal([]byte(tt.json), &show); err != nil {
			t.Fatal(err)
		}
		for kind, m := range map[string][]int{
			"movie": ids(movie.AsMedia().Similar),
			"show":  ids(show.AsMedia().Similar),
		} {
			if len(m) != len(tt.want) {
				t.Errorf("%s (%s): got ids %v, want %v", tt.name, kind, m, tt.want)
				continue
			}
			for i := range m {
				if m[i] != tt.want[i] {
					t.Errorf("%s (%s): got ids %v, want %v", tt.name, kind, m, tt.want)
					break
				}
			}
		}
	}
}

func ids(media []domain.Media) []int {
	var r []int
	for _, m := range media {
		r = append(r, m.IDs.TMDB)
	}
	return r
}
