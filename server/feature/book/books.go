package book

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/image"
	"github.com/sbondCo/Watcharr/media/openlibrary"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The naming might be confusing looking at this code later.. for the most part
// here "Book"="Work".
// Generally, the term "Book" can be used to reference a "Work" or an "Edition"
// of a Work. Hopefully this note makes this less confusing.

type Service struct {
	db          *gorm.DB
	openLibrary *openlibrary.OpenLibrary
}

func NewService(db *gorm.DB, openLibrary *openlibrary.OpenLibrary) *Service {
	return &Service{
		db,
		openLibrary,
	}
}

// Cache(save) work to our table
func (s *Service) save(c *entity.Book, onlyUpdate bool) error {
	slog.Info("save: Saving book to db", "olid", c.OLID, "title", c.Title)
	if c.OLID == "" || c.Title == "" {
		slog.Error("save: content missing id or title!",
			"olid", c.OLID, "title", c.Title)
		return errors.New("book missing id or title")
	}

	if c.OLCoverID != nil {
		coverUrl := fmt.Sprintf(
			"%v/w/id/%v-L.jpg", openlibrary.CoverBaseUrl, *c.OLCoverID)
		p, err := image.NewSaver(s.db, "books", image.ValidateOptions{}).
			DownloadAndInsertFromUrl(coverUrl)
		if err != nil {
			slog.Error("save: Failed to cache book cover.", "error", err)
		} else {
			slog.Debug("save: Got book cover", "p", p)
			c.CoverID = &p.ID
		}
	}

	var res *gorm.DB
	if onlyUpdate {
		// We only want to update an existing row, if it exists.
		res = s.db.Model(&entity.Book{}).Where("ol_id = ?", c.OLID).Updates(c)
		if res.Error != nil {
			slog.Error("save: Error updating db", "error", res.Error)
			return errors.New("failed to update cache")
		}
	} else {
		// On conflict, update existing row with details incase any were updated/missing.
		res = s.db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "ol_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"title",
				"description",
				"ol_cover_id",
				"cover_id",
				"release_date",
				"rating_average",
				"rating_count",
				"subjects",
				"authors",
			}),
		}).Create(&c)
		if res.Error != nil {
			// Error if anything but unique contraint error
			if res.Error != gorm.ErrDuplicatedKey {
				slog.Error("save: Error adding to db", "error", res.Error)
				return errors.New("failed to cache")
			}
		}
	}
	return nil
}

func (s *Service) cache(
	w openlibrary.WorkResponse,
	onlyUpdate bool,
) (entity.Book, error) {
	slog.Debug("cache", "book_details", w)

	c := entity.Book{
		OLID:          w.ID(),
		Title:         w.Title,
		Description:   string(w.Description),
		RatingAverage: w.Search.RatingsAverage,
		RatingCount:   w.Search.RatingsCount,
		Subjects:      strings.Join(w.Subjects, "|"),
	}
	if coverID := w.FirstCoverID(); coverID != 0 {
		c.OLCoverID = &coverID
	}
	// Release Date.
	if d := w.Search.ReleaseDate(); !d.IsZero() {
		c.ReleaseDate = &d
	}
	// Author(s).
	for _, v := range w.Search.AuthorsAsMediaPerson() {
		c.Authors = append(c.Authors, entity.BookAuthor{
			OLID: v.ID,
			Name: v.Name,
		})
	}

	err := s.save(&c, onlyUpdate)
	if err != nil {
		slog.Error("cache: Failed to save book!", "error", err)
		return entity.Book{}, errors.New("failed to save book")
	}

	return c, nil
}

func (s *Service) GetOrCache(olid string) (entity.Book, error) {
	var book entity.Book
	s.db.Where("ol_id = ?", olid).Find(&book)

	if book.ID != 0 {
		return book, nil
	}

	// Create book if not found from our db
	slog.Debug("GetOrCache: Book not in db, fetching...")

	resp, err := s.openLibrary.Work(olid)
	if err != nil {
		slog.Error("GetOrCache: content api request failed", "error", err)
		return book, errors.New("failed to find requested book")
	}

	book, err = s.cache(resp, false)
	if err != nil {
		slog.Error("GetOrCache: failed to cache book",
			"olid", olid, "err", err)
		return book, errors.New("failed to cache")
	}

	return book, nil
}
