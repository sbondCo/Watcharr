package tag

import (
	"errors"
	"log/slog"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/domain"
	"gorm.io/gorm"
)

// I think tags will be private for the user.
// If the user wants to make a public list, they should make a custom view.
// Hi from 2026, the above sounds stupid, why dont you just combine custom view features into tags view..

var (
	// Tag doesnt exist error.
	// Also used when tag might exist but we don't want the wrong user to know.
	ErrNotExist = errors.New("tag does not exist")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db,
	}
}

func (s *Service) GetTags(userId uint) ([]entity.Tag, error) {
	tags := new([]entity.Tag)
	res := s.db.Model(&entity.Tag{}).Where("user_id = ?", userId).Find(&tags)
	if res.Error != nil {
		slog.Error("getTags: Failed getting tags from database", "error", res.Error.Error())
		return []entity.Tag{}, errors.New("failed getting tags")
	}
	return *tags, nil
}

// Get tag by user_id and tag_id.
// Importantly: Errors `ErrNotExist` if tag is not found.
//
// This func can be used for verifying ownership of a tag (userID owns tagID),
// so it shouldn't have uneccesary joins, etc, just keep this a simple query.
// IF we need more, make another func.
func (s *Service) GetTag(userId uint, tagId uint) (entity.Tag, error) {
	tag := new(entity.Tag)
	res := s.db.
		Model(&entity.Tag{}).
		Where("id = ? AND user_id = ?", tagId, userId).
		Find(&tag)
	if res.Error != nil {
		slog.Error("getTag: Failed getting tag from database",
			"tag_id", tagId, "error", res.Error.Error())
		return entity.Tag{}, errors.New("failed getting tag")
	}
	if tag.ID == 0 {
		slog.Error("getTag: Tag does not exist for this user.",
			"user_id", userId, "tag_id", tagId)
		return entity.Tag{}, ErrNotExist
	}
	return *tag, nil
}

// This method should only be used when we don't have the tagId
// (eg: when we are importing data) because this is not technically
// reliable, since users can have multiple tags with the same name/colors
// (realistically they probably won't, but...).
func (s *Service) GetTagByNameAndColor(
	userId uint,
	tagName string,
	tagColor string,
	tagBgColor string,
) (entity.Tag, error) {
	tag := new(entity.Tag)
	res := s.db.
		Model(&entity.Tag{}).
		Where("name = ? AND user_id = ? AND color = ? AND bg_color = ?",
			tagName, userId, tagColor, tagBgColor).
		Preload("Watched").
		Find(&tag)
	if res.Error != nil {
		slog.Error("getTagByNameAndColor: Failed getting tag from database", "error", res.Error.Error())
		return entity.Tag{}, errors.New("failed getting tag")
	}
	if tag.ID == 0 {
		slog.Error("getTagByNameAndColor: Tag does not exist for this user.", "user_id", userId)
		return entity.Tag{}, ErrNotExist
	}
	return *tag, nil
}

// Let user create a tag.
func (s *Service) Add(userId uint, tr domain.TagAddRequest) (entity.Tag, error) {
	if tr.Name == "" {
		return entity.Tag{}, errors.New("tag must have a name")
	}
	tag := entity.Tag{UserID: userId, Name: tr.Name, Color: tr.Color, BgColor: tr.BgColor}
	res := s.db.Create(&tag)
	if res.Error != nil {
		slog.Error("Error adding tag to database", "error", res.Error.Error())
		return entity.Tag{}, errors.New("failed adding new tag to database")
	}
	slog.Debug("Adding tag", "added_tag", tag)
	return tag, nil
}

// Let user update one of their tags (replaces).
func (s *Service) Update(userId uint, tagId uint, tr domain.TagAddRequest) error {
	if tr.Name == "" {
		return errors.New("tag must have a name")
	}
	tag := entity.Tag{Name: tr.Name, Color: tr.Color, BgColor: tr.BgColor}
	res := s.db.Where("id = ? AND user_id = ?", tagId, userId).Updates(&tag)
	if res.Error != nil {
		slog.Error("Error updating tag in database", "error", res.Error.Error())
		return errors.New("failed updating tag in database")
	}
	if res.RowsAffected == 0 {
		slog.Error("updateTag: Zero rows affected.. tag likely does not exist",
			"tag_id", tagId, "user_id", userId)
		return ErrNotExist
	}
	slog.Debug("updateTag:", "updated_tag", tag)
	return nil
}

// Returns error if query fails or tag does NOT exist.
func (s *Service) Exists(userId uint, tagId uint) error {
	var c int64
	err := s.db.
		Model(&entity.Tag{}).
		Where("id = ? AND user_id = ?", tagId, userId).
		Count(&c).
		Error
	if err != nil {
		slog.Error("Exists: Getting tag failed!", "error", err, "tag_id", tagId)
		return errors.New("failed lookup")
	}
	if c <= 0 {
		slog.Error("Exists: Tag not found.")
		return ErrNotExist
	}
	return nil
}

// Let user delete their own tag.
func (s *Service) Delete(userId uint, tagId uint) error {
	if tagId == 0 {
		return errors.New("no tag id provided")
	}
	slog.Debug("DeleteTag:", "tag_id", tagId, "user_id", userId)
	// Verify ownership of the tag, this is important since our delete queries
	// below CANT (watched_tags can't and our GORM query will delete them even
	// if the main tag wasn't found).
	err := s.Exists(userId, tagId)
	if err != nil {
		slog.Error("DeleteTag: Couldn't confirm existence of tag.", "error", err)
		return ErrNotExist
	}
	// Select("Watched") so relations in watched_tags table are removed too.
	// ID is passed in the .Delete param so the .Select call can do it's job (relies on the primary key).
	res := s.db.
		Unscoped().
		Where("id = ? AND user_id = ?", tagId, userId).
		Select("Watched").
		Delete(&entity.Tag{ID: tagId})
	if res.Error != nil {
		slog.Error("DeleteTag: Error deleting tag from database",
			"error", res.Error, "tag_id", tagId, "user_id", userId)
		return errors.New("failed deleting tag from database")
	}
	if res.RowsAffected == 0 {
		slog.Error("DeleteTag: Zero rows affected.. tag must not exist for user",
			"tag_id", tagId, "user_id", userId)
		return ErrNotExist
	}
	return nil
}
