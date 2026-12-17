package openlibrary

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/util"
	"github.com/sbondCo/Watcharr/util/rating"
	"github.com/sbondCo/Watcharr/util/termwhitelist"
)

// Covers Note: Even though we can get covers via OLID, its more reliable (in my
// small experience) if we prefer using CoverIDs (especially less popular works).

type SearchResponse struct {
	Found int                  `json:"num_found"`
	Docs  []SearchResponseBook `json:"docs"`

	// Total pages - calculated by us.
	TotalPages int
}

type SearchResponseBook struct {
	Key              string   `json:"key"`
	Title            string   `json:"title"`
	AuthorKey        []string `json:"author_key"`
	AuthorName       []string `json:"author_name"`
	Isbn             []string `json:"isbn"`
	FirstPublishYear int      `json:"first_publish_year"`
	RatingsAverage   float64  `json:"ratings_average"`
	RatingsCount     uint     `json:"ratings_count"`
	CoverID          int      `json:"cover_i"`
}

func (t *SearchResponseBook) AsMedia() domain.Media {
	m := domain.Media{
		Type: domain.MediaTypeOLWork,
		IDs: domain.MediaIDs{
			OL: keyToOLID(t.Key),
		},
		Name: t.Title,
		// OL Ratings are out of 5. eg 4.1822/5 - translate this into 84/100.
		Rating:      uint(rating.Of5to100(t.RatingsAverage)),
		RatingCount: t.RatingsCount,
		Homepage:    "https://openlibrary.org" + t.Key,
		// No description in Search responses, just show Authors.
		Summary: strings.Join(t.AuthorName, ", "),
		Authors: t.AuthorsAsMediaPerson(),
	}
	if d := t.ReleaseDate(); !d.IsZero() {
		m.ReleaseDate = d
	}
	if t.CoverID > 0 {
		m.ExtPosterPath = strconv.Itoa(t.CoverID)
	}
	return m
}

// Parses `FirstPublishYear` into time.Time.
// Can return zero value if `FirstPublishYear` not set, so check!
func (t *SearchResponseBook) ReleaseDate() time.Time {
	if t.FirstPublishYear <= 0 {
		return time.Time{}
	}
	return time.Date(t.FirstPublishYear, 1, 1, 0, 0, 0, 0, time.UTC)
}

func (t *SearchResponseBook) AuthorsAsMediaPerson() []domain.MediaPerson {
	var a []domain.MediaPerson
	if len(t.AuthorKey) == 0 || len(t.AuthorKey) != len(t.AuthorName) {
		// Sanity check.
		// If OL author* arrays dont match in length, assume something went
		// wrong on their side and don't try matching.
		return a
	}
	for i := range t.AuthorKey {
		a = append(a, domain.MediaPerson{
			// Person OLID
			ID:   t.AuthorKey[i],
			Name: t.AuthorName[i],
		})
	}
	return a
}

// OpenLibrary usually seems to return a string, but can also return an
// object like: `{type: "/type/text", value: "actual description"}`. For works
// at least (update, i've seen it on authors now too eg `authors/OL26320A`).
type Description string

func (d *Description) UnmarshalJSON(b []byte) error {
	// Try unmarshal into string first since it seems most common response.
	var s string
	if json.Unmarshal(b, &s) == nil {
		*d = Description(s)
		return nil
	}
	// Then try object format..
	var obj struct {
		Value string `json:"value"`
	}
	if json.Unmarshal(b, &obj) == nil {
		*d = Description(obj.Value)
	}
	return nil
}

type WorkResponse struct {
	Key         string      `json:"key"`
	Title       string      `json:"title"`
	Description Description `json:"description"`
	Covers      []int       `json:"covers"`
	Subjects    []string    `json:"subjects"`

	// Stuff our service adds

	Search SearchResponseBook `json:"-"`
}

func (t *WorkResponse) ID() string {
	return keyToOLID(t.Key)
}

func (t *WorkResponse) AsMedia() domain.Media {
	sm := t.Search.AsMedia() // Note: `Search` can be empty if its req failed!

	m := domain.Media{
		Type: domain.MediaTypeOLWork,
		IDs: domain.MediaIDs{
			OL: t.ID(),
		},
		Name:     t.Title,
		Homepage: "https://openlibrary.org" + t.Key,
		Summary:  string(t.Description),

		ReleaseDate: sm.ReleaseDate,
		Rating:      sm.Rating,
		RatingCount: sm.RatingCount,
		Authors:     sm.Authors,
	}
	// Subjects
	for _, v := range termwhitelist.BookOnlyGenres(t.Subjects) {
		m.Genres = append(m.Genres, domain.MediaGenre{
			ID:   strings.ReplaceAll(v, " ", "_"),
			Name: v,
		})
	}
	// ExtPosterPath
	if id := t.FirstCoverID(); id > 0 {
		m.ExtPosterPath = strconv.Itoa(id)
	}
	return m
}

// Gets first valid CoverID.
func (t *WorkResponse) FirstCoverID() int {
	// If the Work doesn't have any Covers returned for some reason (which I
	// have seen happen), the default from search should be used:
	cid := t.Search.CoverID
	// I've seen some ids in the array be `-1`, which probably isn't a real
	// thing, so we'll look for the first real id.
	for _, v := range t.Covers {
		if v > 0 {
			cid = v
			break
		}
	}
	return cid
}

type AuthorResponse struct {
	Name      string      `json:"name"`
	Bio       Description `json:"bio"`
	BirthDate string      `json:"birth_date"`
	DeathDate string      `json:"death_date"`
	Photos    []int       `json:"photos"`
	Links     []struct {
		Title string `json:"title"`
		URL   string `json:"url"`
	} `json:"links"`
}

func (t *AuthorResponse) AsPersonDetailsResponse() domain.PersonDetailsResponse {
	m := domain.PersonDetailsResponse{
		Name:      t.Name,
		Biography: string(t.Bio),
	}

	// Dates
	if date, err := time.Parse("02 January 2006", t.BirthDate); err == nil {
		m.Birthday = date
	}
	if date, err := time.Parse("02 January 2006", t.DeathDate); err == nil {
		m.Deathday = date
	}
	// Age
	m.Age = util.GetAge(m.Birthday, m.Deathday)

	// Same as Works covers, I've seem some responses with `-1` in the list, so
	// look for first number that looks like an ID.
	for _, v := range t.Photos {
		if v > 0 {
			m.ExtPosterPath = strconv.Itoa(v)
			break
		}
	}

	if len(t.Links) > 0 {
		// We could possibly add a check on the 'Title' of the link to ensure we
		// return the "Official Site", but it seems inconsistent so probably no
		// point right now.
		m.Homepage = t.Links[0].URL
	}

	return m
}

type AuthorWorksResponse struct {
	Size    int            `json:"size"`
	Entries []WorkResponse `json:"entries"`
}
