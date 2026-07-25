package tmdb

import (
	"log/slog"
	"strconv"
)

// fillMissingOverviews backfills empty search-result overviews from an en-US
// run of the same search, when a non-English metadata language is set: TMDB
// returns an empty overview for entries with no translation in that language.
// One extra request, and only when something is actually missing.
func (t *TMDB) fillMissingOverviews(ep string, params map[string]string, results []*SearchResult) {
	if t.GetLang() == "en-US" {
		return
	}
	missing := false
	for _, r := range results {
		if r.Overview == "" {
			missing = true
			break
		}
	}
	if !missing {
		return
	}
	p := make(map[string]string, len(params)+1)
	for k, v := range params {
		p[k] = v
	}
	p["language"] = "en-US"
	en := new(SearchResponse[SearchResult])
	if err := t.req(ep, p, &en); err != nil {
		slog.Warn("fillMissingOverviews: en-US search failed", "endpoint", ep, "error", err)
		return
	}
	// Movies and shows can share an id in a multi search, so key on both.
	key := func(r *SearchResult) string { return r.MediaType + ":" + strconv.Itoa(r.ID) }
	enOverview := make(map[string]string, len(en.Results))
	for i := range en.Results {
		enOverview[key(&en.Results[i])] = en.Results[i].Overview
	}
	for _, r := range results {
		if r.Overview == "" {
			r.Overview = enOverview[key(r)]
		}
	}
}
