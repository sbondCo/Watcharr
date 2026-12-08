// Trakt.tv importer.

package imprt

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/job"
	"github.com/sbondCo/Watcharr/util"
)

var (
	ErrFailedParse = errors.New("reading or parsing file failed")
)

type TraktImportResponse struct {
	JobId string `json:"jobId"`
}

type TraktService struct {
	s *Service
}

func NewTraktService(s *Service) *TraktService {
	return &TraktService{
		s,
	}
}

type TraktMediaIDs struct {
	Tmdb  int `json:"tmdb"`
	Trakt int `json:"trakt"`
}

type TraktEpisodeIDs struct {
	Trakt int `json:"trakt"`
}

type TraktMediaBase struct {
	Type  string `json:"type"`
	Movie struct {
		Ids   TraktMediaIDs `json:"ids"`
		Year  int           `json:"year"`
		Title string        `json:"title"`
	} `json:"movie"`
	Episode struct {
		Ids    TraktEpisodeIDs `json:"ids"`
		Title  string          `json:"title"`
		Number int             `json:"number"`
		Season int             `json:"season"`
	} `json:"episode"`
	Show struct {
		Ids           TraktMediaIDs `json:"ids"`
		Year          int           `json:"year"`
		Title         string        `json:"title"`
		AiredEpisodes int           `json:"aired_episodes"`
	} `json:"show"`
}

type TraktWatchedHistory struct {
	TraktMediaBase
	ID        int64     `json:"id"`
	WatchedAt time.Time `json:"watched_at"`
}

type TraktList struct {
	TraktMediaBase
	ID       int       `json:"id"`
	ListedAt time.Time `json:"listed_at"`
	Notes    string    `json:"notes"`
}

type TraktRating struct {
	TraktMediaBase
	Rating int `json:"rating"`
	// RatedAt time.Time `json:"rated_at"`
}

// The format of the lists-lists.json (which holds an index of all lists the
// user has).
type TraktListIndex struct {
	Name string `json:"name"`
	Type string `json:"type"`
	IDs  struct {
		Slug  string `json:"slug"`
		Trakt uint   `json:"trakt"`
	} `json:"ids"`
}

type TraktImportMap = map[string]domain.ImportRequest

// `tmdbId` is for the movie or show (not for episodes).
func (t *TraktService) makeTraktMapKey(ct domain.ImportContentType, tmdbId int) string {
	return string(ct) + strconv.Itoa(tmdbId)
}

func (t *TraktService) TraktImportWatched(
	userId uint,
	z *zip.Reader,
) (TraktImportResponse, error) {
	jobId, err := job.AddUniqueJob("trakt_import", userId)
	if err != nil {
		slog.Error("TraktImportWatched: Failed to create a job",
			"error", err)
		return TraktImportResponse{}, err
	}

	job.UpdateJobStatus(jobId, userId, job.JOB_RUNNING)

	go t.start(
		jobId,
		userId,
		z,
	)

	return TraktImportResponse{JobId: jobId}, nil
}

func (t *TraktService) start(jobID string, userID uint, z *zip.Reader) {
	impmap := TraktImportMap{}

	var ratingFiles []*zip.File
	var listFiles []*zip.File // custom list files that would be found in listsIndex
	var listsIndex []TraktListIndex

	for i := range z.File {
		f := z.File[i]
		slog.Debug("start", "found_file", f.Name)
		// We can process watched list files now (to build our import map),
		// others we store for future enrichment loops.
		switch {
		// Has to match `watched-history.json` or `watched-history-1.json`
		case strings.HasPrefix(f.Name, "watched-history"):
			job.UpdateJobCurrentTask(jobID, userID, "processing "+f.Name)
			var wh []TraktWatchedHistory
			err := t.parse(f, &wh)
			if err != nil {
				job.AddJobError(jobID, userID, ErrFailedParse.Error())
			}
			for i := range wh {
				err := t.doHistory(wh[i], impmap)
				if err != nil {
					job.AddJobError(jobID, userID, err.Error())
				}
			}
		case strings.HasPrefix(f.Name, "lists-watchlist"):
			job.UpdateJobCurrentTask(jobID, userID, "processing "+f.Name)
			var wl []TraktList
			err := t.parse(f, &wl)
			if err != nil {
				job.AddJobError(jobID, userID, ErrFailedParse.Error())
			}
			for i := range wl {
				t.doWatchlist(wl[i], impmap)
			}
		case strings.HasPrefix(f.Name, "ratings-"):
			ratingFiles = append(ratingFiles, f)
		case strings.HasPrefix(f.Name, "lists-list-"):
			listFiles = append(listFiles, f)
		case f.Name == "lists-lists.json":
			err := t.parse(f, &listsIndex)
			if err != nil {
				job.AddJobError(jobID, userID, "couldn't parse lists index")
			}
		}
	}

	for i := range ratingFiles {
		f := ratingFiles[i]
		var r []TraktRating
		err := t.parse(f, &r)
		if err != nil {
			job.AddJobError(jobID, userID, ErrFailedParse.Error())
		}
		for i := range r {
			err := t.doRating(r[i], impmap)
			if err != nil {
				job.AddJobError(jobID, userID, err.Error())
			}
		}
	}

	// For use by the listsIndex loop below.
	var getListFile = func(name string) *zip.File {
		for i := range listFiles {
			f := listFiles[i]
			if f.Name == name {
				return f
			}
		}
		return nil
	}

	for _, v := range listsIndex {
		if v.Type != "personal" {
			continue
		}
		fileName := fmt.Sprintf("lists-list-%v-%v.json", v.IDs.Trakt, v.IDs.Slug)
		f := getListFile(fileName)
		if f == nil {
			job.AddJobError(
				jobID, userID,
				fmt.Sprintf("Couldn't find list file (%v).", fileName),
			)
			continue
		}
		var l []TraktList
		err := t.parse(f, &l)
		if err != nil {
			job.AddJobError(
				jobID, userID,
				fmt.Sprintf("Couldn't parse list file (%v).", fileName),
			)
			continue
		}
		for _, li := range l {
			err := t.doCustomList(v, li, impmap)
			if err != nil {
				job.AddJobError(jobID, userID, err.Error())
				continue
			}
		}
	}

	// Loop over `impmap` and finally import everything.
	for _, v := range impmap {
		ir, err := t.s.ImportContent(userID, v)
		if err != nil || ir.Type == domain.IMPORT_FAILED {
			slog.Error("start: ImportContent failed!",
				"error", err, "response_type", ir.Type, "import_obj", v)
			job.AddJobError(
				jobID, userID,
				fmt.Sprintf(
					"Failed to import (%v/%v) as %v %v",
					v.Type, v.TmdbID, v.Status, ir.Type,
				),
			)
		}
	}

	job.UpdateJobStatus(jobID, userID, job.JOB_DONE)
}

func (t *TraktService) parse(f *zip.File, o any) error {
	slog.Debug("parse", "file", f.Name)

	rc, err := f.Open()
	if err != nil {
		slog.Error("parse: open fail", "error", err)
		return err
	}
	defer rc.Close()

	// 10mib should be a very generous limit, but i can't be certain cuz i'm not
	// testing with 10 years of data or anything.
	b, err := util.LimitedReadAll(rc, 10*util.Mebibyte)
	if err != nil {
		slog.Error("parse: read fail", "error", err)
		return err
	}

	err = json.Unmarshal(b, o)
	if err != nil {
		slog.Error("parse: fail", "error", err)
		return err
	}

	return nil
}

func (t *TraktService) doHistory(v TraktWatchedHistory, impmap TraktImportMap) error {
	var (
		title          string
		tmdbId         int
		contentType    domain.ImportContentType
		watchedEpisode entity.WatchedEpisode
	)
	switch v.Type {
	case "show", "episode":
		title = v.Show.Title
		tmdbId = v.Show.Ids.Tmdb
		contentType = domain.ImportContentTypeShow
		if v.Type == "episode" {
			watchedEpisode = entity.WatchedEpisode{
				SeasonNumber:  v.Episode.Season,
				EpisodeNumber: v.Episode.Number,
				Status:        entity.FINISHED,
				CreatedAt:     v.WatchedAt,
			}
			slog.Debug("doHistory: Processing an episode.", "showTitle", title,
				"season", v.Episode.Season, "episode", v.Episode.Number)
		} else {
			slog.Debug("doHistory: Processing a show.",
				"contentTitle", title, "contentTmdbId", tmdbId)
		}
	case "movie":
		title = v.Movie.Title
		tmdbId = v.Movie.Ids.Tmdb
		contentType = domain.ImportContentTypeMovie
		slog.Debug("doHistory: Processing a movie.",
			"contentTitle", title, "contentTmdbId", tmdbId)
	}

	if tmdbId == 0 {
		slog.Debug("doHistory: Item had no tmdb id. Cannot process.")
		return fmt.Errorf("Failed to process history: %v type: %v tmdbID: %v error: no tmdb id",
			title, v.Type, tmdbId)
	}

	mapKey := t.makeTraktMapKey(contentType, tmdbId)
	if e, ok := impmap[mapKey]; ok {
		e.WatchedEpisodes = append(impmap[mapKey].WatchedEpisodes, watchedEpisode)
		if v.Type == "movie" {
			e.DatesWatched = append(impmap[mapKey].DatesWatched, v.WatchedAt)
		}
		impmap[mapKey] = e
	} else {
		impmap[mapKey] = domain.ImportRequest{
			Type:            contentType,
			TmdbID:          tmdbId,
			Status:          entity.FINISHED,
			DatesWatched:    []time.Time{v.WatchedAt},
			WatchedEpisodes: []entity.WatchedEpisode{watchedEpisode},
		}
	}
	return nil
}

// Trakt watchlist is your PLANNED items.
func (t *TraktService) doWatchlist(v TraktList, impmap TraktImportMap) {
	slog.Debug("doWatchlist: Processing watchlist item", "item", v)
	var (
		contentType domain.ImportContentType
		tmdbId      int
	)
	switch v.Type {
	case "show", "episode":
		tmdbId = v.Show.Ids.Tmdb
		contentType = domain.ImportContentTypeShow
		if v.Type == "episode" {
		}
	case "movie":
		tmdbId = v.Movie.Ids.Tmdb
		contentType = domain.ImportContentTypeMovie
	}
	mapKey := t.makeTraktMapKey(contentType, tmdbId)
	if mv, ok := impmap[mapKey]; ok {
		// If item already exists in impmap, set its status to planned.
		if v.Type == "episode" {
			// For episode entries, we have to find the WatchedEpisode to set its status to planned.
			weFound := false
			for i, we := range mv.WatchedEpisodes {
				if we.SeasonNumber == v.Episode.Season && we.EpisodeNumber == v.Episode.Number {
					we.Status = entity.PLANNED
					mv.WatchedEpisodes[i] = we
					weFound = true
					break
				}
			}
			if !weFound {
				mv.WatchedEpisodes = append(mv.WatchedEpisodes, entity.WatchedEpisode{
					SeasonNumber:  v.Episode.Season,
					EpisodeNumber: v.Episode.Number,
					Status:        entity.PLANNED,
					CreatedAt:     v.ListedAt,
				})
			}
			impmap[mapKey] = mv
		} else {
			mv.Status = entity.PLANNED
			if v.Notes != "" {
				// episodes dont support notes in watcharr
				mv.Thoughts = v.Notes
			}
			impmap[mapKey] = mv
		}
	} else {
		// If the item does not exist in impmap, create it and set it to planned.
		ti := domain.ImportRequest{
			Type:   contentType,
			TmdbID: tmdbId,
			Status: entity.PLANNED,
		}
		if v.Type == "episode" {
			ti.WatchedEpisodes = []entity.WatchedEpisode{{
				SeasonNumber:  v.Episode.Season,
				EpisodeNumber: v.Episode.Number,
				Status:        entity.PLANNED,
				CreatedAt:     v.ListedAt,
			}}
		} else {
			// episodes dont support notes in watcharr
			ti.Thoughts = v.Notes
		}
		impmap[mapKey] = ti
	}
}

func (t *TraktService) doRating(v TraktRating, impmap TraktImportMap) error {
	slog.Debug("startTraktImport: Processing rating item", "item", v)
	var (
		title       string
		contentType domain.ImportContentType
		tmdbId      int
	)
	switch v.Type {
	case "show", "episode":
		title = v.Show.Title
		tmdbId = v.Show.Ids.Tmdb
		contentType = domain.ImportContentTypeShow
		if v.Type == "episode" {
			title = v.Episode.Title
		}
	case "movie":
		title = v.Movie.Title
		tmdbId = v.Movie.Ids.Tmdb
		contentType = domain.ImportContentTypeMovie
	}
	mapKey := t.makeTraktMapKey(contentType, tmdbId)
	if mv, ok := impmap[mapKey]; ok {
		if v.Type == "episode" {
			// For episode entries, we have to find the WatchedEpisode to set its rating.
			epFound := false
			for i, we := range mv.WatchedEpisodes {
				if we.SeasonNumber == v.Episode.Season && we.EpisodeNumber == v.Episode.Number {
					we.Rating = int8(v.Rating)
					mv.WatchedEpisodes[i] = we
					epFound = true
					break
				}
			}
			impmap[mapKey] = mv
			if !epFound {
				return fmt.Errorf("episode rating of %d for %s not imported. The episode does not exist in your history or watchlist.", v.Rating, title)
			}
		} else {
			mv.Rating = float64(v.Rating)
			impmap[mapKey] = mv
		}
	} else {
		// Item should be in toImport by now (from history or watchlist) if it has a rating, otherwise we won't import it
		return fmt.Errorf("cannot import rating of %d for %s. The main content does not exist in your history or watchlist. type: %s", v.Rating, title, v.Type)
	}
	return nil
}

// Process user custom lists by adding to import items to them.
func (t *TraktService) doCustomList(
	l TraktListIndex,
	v TraktList,
	impmap TraktImportMap,
) error {
	var (
		contentType domain.ImportContentType
		tmdbId      int
	)
	switch v.Type {
	case "show":
		tmdbId = v.Show.Ids.Tmdb
		contentType = domain.ImportContentTypeShow
	case "movie":
		tmdbId = v.Movie.Ids.Tmdb
		contentType = domain.ImportContentTypeMovie
	}
	mapKey := t.makeTraktMapKey(contentType, tmdbId)
	if mv, ok := impmap[mapKey]; ok {
		mv.Tags = append(mv.Tags, domain.TagAddRequest{
			Name: l.Name,
			// Current importer logic matches to existing tags via name AND color,
			// so to keep it simple and since trakt doesn't do anything like that,
			// we will always use same colors so just a unique name is needed.
			Color:   "#fff",
			BgColor: "#000",
		})
		impmap[mapKey] = mv
	} else {
		return fmt.Errorf("cannot add %v/%v to tag %v", contentType, tmdbId, l.Name)
	}
	return nil
}
