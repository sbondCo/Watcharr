package openlibrary

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	gocache "github.com/robfig/go-cache"
	"github.com/sbondCo/Watcharr/cache"
	"github.com/sbondCo/Watcharr/util"
)

// inmemory content cache
var Store = gocache.New(time.Hour*24, time.Minute)

const (
	// see https://openlibrary.org/dev/docs/api/covers
	CoverBaseUrl string = "https://covers.openlibrary.org"
)

type OpenLibrary struct{}

func New() *OpenLibrary {
	return &OpenLibrary{}
}

// Make an API request at the provided path `ep` and the given params `p`.
//
// If the method returns no error, it is guaranteed that `resp` now contains the JSON response.
func (o *OpenLibrary) apiRequest(ep string, p map[string]string, resp interface{}) error {
	slog.Debug("apiRequest", "endpoint", ep, "params", p)
	uri, err := url.Parse("https://openlibrary.org" + ep)
	if err != nil {
		return errors.New("failed to parse api uri")
	}

	// Query params
	params := url.Values{}
	for k, v := range p {
		params.Add(k, v)
	}
	uri.RawQuery = params.Encode()

	req, err := http.NewRequest("GET", uri.String(), nil)
	if err != nil {
		return err
	}

	// NOTE: I'm not sure if this is technically correct (what they want?).
	// Looking at their docs/the register form, I've realised that this
	// User-Agent header makes less sense for us since we are a self-hosted app,
	// so a bunch of random ip addresses will be associated with the same UA..
	// I don't think we would have that many reqs per second among all users,
	// so we may be ok, but consider having this UA be configurable by server
	// admins (or maybe removing it??). Or maybe I'm overthinking their wording.
	req.Header.Set("User-Agent", "Watcharr (watcharr@sbond.co)")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return err
	}

	if !(res.StatusCode >= 200 && res.StatusCode <= 299) {
		slog.Error("apiRequest: Bad status code!", "status_code", res.StatusCode)
		return errors.New(string(body))
	}

	err = json.Unmarshal(body, &resp)
	if err != nil {
		slog.Error("apiRequest: Failed to parse response body", "err", err)
		return err
	}

	return nil
}

type SearchOptions struct {
	// Search term.
	Query string
	// Author OLID to filter by.
	AuthorKey string
	// Sort. See OL source, look for `sorts` var:
	// https://github.com/internetarchive/openlibrary/blob/master/openlibrary/plugins/worksearch/schemes/works.py#L171
	Sort string
	// Page to load.
	Page int
	// Page limit.
	PageLimit int
}

func (so *SearchOptions) Valid() bool {
	if so.Query == "" && so.AuthorKey == "" {
		// A query of some form is necessary!
		return false
	}
	if so.Page == 0 {
		so.Page = 1
	}
	if so.PageLimit == 0 {
		so.PageLimit = 40
	}
	return true
}

// Search books.
//
// For reference, see [Search Docs].
//
// [Search Docs]: https://openlibrary.org/dev/docs/api/search
func (o *OpenLibrary) Search(so SearchOptions) (SearchResponse, error) {
	resp := new(SearchResponse)
	if !so.Valid() {
		return *resp, errors.New("request is invalid")
	}
	cacheKey := cache.CreateCacheKey("Search",
		so.Query, so.AuthorKey, so.Sort, so.Page, so.PageLimit)
	if cache.GetCache(Store, cacheKey, &resp) {
		slog.Debug("Search: Returning cache.")
		return *resp, nil
	}
	p := map[string]string{
		"fields": "key,author_key,author_name,first_publish_year,title," +
			"ratings_average,ratings_count,cover_i",
		"page":  strconv.Itoa(so.Page),
		"limit": strconv.Itoa(so.PageLimit),
	}
	if so.Query != "" {
		p["q"] = so.Query
	}
	if so.AuthorKey != "" {
		p["author_key"] = so.AuthorKey
	}
	if so.Sort != "" {
		p["sort"] = so.Sort
	}
	if err := o.apiRequest("/search.json", p, resp); err != nil {
		return SearchResponse{}, err
	}
	resp.TotalPages = util.CalcPageCount(so.PageLimit, resp.Found)
	Store.Set(cacheKey, resp, time.Hour*24)
	return *resp, nil
}

// Get a book by its Open Library ID (olid). See [Works API].
//
// [Works API]: https://openlibrary.org/dev/docs/api/books
func (o *OpenLibrary) Work(id string) (WorkResponse, error) {
	resp := new(WorkResponse)
	cacheKey := cache.CreateCacheKey("Work", id)
	if cache.GetCache(Store, cacheKey, &resp) {
		slog.Debug("Work: Returning cache.")
		return *resp, nil
	}
	// The OL /works endpoint WILL returns editions if an edition id is provided,
	// we don't want that here, so enforce it.
	if !strings.HasSuffix(id, "W") {
		return *resp, errors.New("invalid id, must be of a work")
	}
	path := fmt.Sprintf("/works/%s.json", id)
	if err := o.apiRequest(path, map[string]string{}, resp); err != nil {
		return *resp, err
	}

	// Get details missing from works api responses from search api.
	// NOTE This usage doesn't seem to be documented, but you can see links that
	// use this on OpenLibrary pages (eg the More by this author link), so it
	// should be fine to use too.
	if sresp, err := o.Search(SearchOptions{Query: "key:/works/" + id}); err == nil {
		if len(sresp.Docs) > 0 {
			resp.Search = sresp.Docs[0]
		} else {
			slog.Warn("Work: Search succeeded, but no results found!")
		}
	} else {
		slog.Error("Work: Search request failed, data will be missing!",
			"error", err)
	}

	Store.Set(cacheKey, resp, time.Hour*24)
	return *resp, nil
}

func (o *OpenLibrary) Author(id string) (AuthorResponse, error) {
	resp := new(AuthorResponse)
	cacheKey := cache.CreateCacheKey("Author", id)
	if cache.GetCache(Store, cacheKey, &resp) {
		slog.Debug("Author: Returning cache.")
		return *resp, nil
	}
	path := fmt.Sprintf("/authors/%s.json", id)
	if err := o.apiRequest(path, map[string]string{}, resp); err != nil {
		return AuthorResponse{}, err
	}
	Store.Set(cacheKey, resp, time.Hour*24)
	return *resp, nil
}

// Get authors works.
// We use the Search API because it supports more options (sort) compared to the
// Authors Works API. We lose the descriptions, but it's a worthy tradeoff for
// properly ordered results.
func (o *OpenLibrary) AuthorWorks(id string) (SearchResponse, error) {
	// TODO At some point, might be worth adding pagination instead of loading
	// everything at once.
	return o.Search(SearchOptions{AuthorKey: id, Sort: "editions", PageLimit: 1000})
}
