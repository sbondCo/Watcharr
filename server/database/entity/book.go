package entity

import (
	"time"

	"github.com/sbondCo/Watcharr/database/dbmodel"
)

// Storing Works (not editions).
type Book struct {
	dbmodel.GormModel

	OLID string `gorm:"uniqueIndex;not null"`

	Title         string
	Description   string
	RatingAverage float64
	RatingCount   uint
	Authors       []BookAuthor `gorm:"serializer:json"`

	// List separated by "|"
	Subjects string

	// optional properties

	ReleaseDate *time.Time

	// The ID of work cover on OpenLibrary.
	// OL returns many, I don't think its necessary to store all of them, just
	// the first.
	OLCoverID *int
	// ID to poster image row (cached book cover)
	CoverID *uint
	Cover   *Image
}

// Used for storing Authors in the books table in json.
// Using json because we currently only need to store this and read it to return
// to user (no extra processing, etc).
// If we need to move this data to another table, I may suggest a combined
// "peoples" table that can handle people from any media db (tmdb[when needed],
// ol, etc), so its more useful. For now, not bothering,
type BookAuthor struct {
	OLID string `json:"o"`
	Name string `json:"n"`
}
