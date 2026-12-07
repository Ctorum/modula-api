package library

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"modula-api/internal/auth"
	"modula-api/internal/infra"
	"modula-api/internal/progressions"
)

const (
	maxFolders   = 100
	maxFavorites = 1000
)

type validator interface{ Validate() error }

func bind(c *gin.Context, in validator) bool {
	err := c.ShouldBindJSON(in)
	if err == nil {
		err = in.Validate()
	}
	if err != nil {
		infra.BadRequest(c, err)
	}
	return err == nil
}

func pathID(c *gin.Context, prefix string) (string, bool) {
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, prefix); err != nil {
		infra.BadRequest(c, err)
		return "", false
	}
	return id, true
}

func owned(c *gin.Context) *gorm.DB {
	return infra.DB.Where("user_id = ?", c.GetString(auth.CtxUserID))
}

func withProgression(db *gorm.DB) *gorm.DB {
	return db.Preload("Progression.User").
		Preload("Progression.Chords", func(db *gorm.DB) *gorm.DB { return db.Order("position asc") })
}

func full(c *gin.Context, model any, limit int64, message string) bool {
	var count int64
	if err := owned(c).Model(model).Count(&count).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, message, err)
		return true
	}
	if count >= limit {
		infra.Fail(c, http.StatusUnprocessableEntity, "Limit reached", nil)
		return true
	}
	return false
}

func ownsFolder(c *gin.Context, id string) bool {
	err := owned(c).First(&Folder{}, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		infra.Fail(c, http.StatusNotFound, "Folder not found", nil)
	} else if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve folder", err)
	}
	return err == nil
}

func GetLibraryService(c *gin.Context) {
	userID := c.GetString(auth.CtxUserID)
	folders := []Folder{}
	var favorites []Favorite
	err := owned(c).Order("lower(name), id").Find(&folders).Error
	if err == nil {
		err = withProgression(owned(c)).Order("created_at desc, id").Find(&favorites).Error
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve library", err)
		return
	}
	out := LibraryOut{Folders: folders, Favorites: make([]FavoriteOut, 0, len(favorites))}
	for _, f := range favorites {
		out.Favorites = append(out.Favorites, toOut(f, userID))
	}
	infra.OK(c, http.StatusOK, "Library retrieved successfully", out)
}

func CreateFolderService(c *gin.Context) {
	var in FolderInput
	if !bind(c, &in) || full(c, &Folder{}, maxFolders, "Failed to create folder") {
		return
	}
	folder := Folder{UserID: c.GetString(auth.CtxUserID), Name: in.Name}
	folder.ID = infra.NewID(infra.PrefixFolder)
	err := infra.DB.Omit(clause.Associations).Create(&folder).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		infra.Fail(c, http.StatusConflict, "A folder with this name already exists", nil)
		return
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to create folder", err)
		return
	}
	infra.OK(c, http.StatusCreated, "Folder created", folder)
}

func RenameFolderService(c *gin.Context) {
	id, ok := pathID(c, infra.PrefixFolder)
	var in FolderInput
	if !ok || !bind(c, &in) {
		return
	}
	res := owned(c).Model(&Folder{}).Where("id = ?", id).Update("name", in.Name)
	if errors.Is(res.Error, gorm.ErrDuplicatedKey) {
		infra.Fail(c, http.StatusConflict, "A folder with this name already exists", nil)
		return
	}
	respond(c, res, "Folder renamed", "Folder not found")
}

func DeleteFolderService(c *gin.Context) {
	if id, ok := pathID(c, infra.PrefixFolder); ok {
		respond(c, owned(c).Delete(&Folder{}, "id = ?", id), "Folder deleted", "Folder not found")
	}
}

func CreateFavoriteService(c *gin.Context) {
	userID := c.GetString(auth.CtxUserID)
	var in FavoriteInput
	if !bind(c, &in) || (in.FolderID != "" && !ownsFolder(c, in.FolderID)) {
		return
	}
	if in.Kind == KindProgression {
		err := infra.DB.First(&progressions.Progression{}, "id = ? AND (public OR user_id = ?)", in.ProgressionID, userID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			infra.Fail(c, http.StatusNotFound, "Progression not found", nil)
			return
		}
		if err != nil {
			infra.Fail(c, http.StatusInternalServerError, "Failed to save favorite", err)
			return
		}
	}

	existing := owned(c).Where("kind = ?", in.Kind)
	if in.Kind == KindProgression {
		existing = existing.Where("progression_id = ?", in.ProgressionID)
	} else {
		positions, err := json.Marshal(in.Positions)
		if err != nil {
			infra.BadRequest(c, err)
			return
		}
		existing = existing.Where("chord_id = ? AND instrument = ? AND positions = ?::jsonb AND capo = ?", in.ChordID, in.Instrument, string(positions), in.Capo)
	}
	var found []Favorite
	if err := withProgression(existing).Limit(1).Find(&found).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save favorite", err)
		return
	}
	if len(found) == 1 {
		infra.OK(c, http.StatusOK, "Already a favorite", toOut(found[0], userID))
		return
	}
	if full(c, &Favorite{}, maxFavorites, "Failed to save favorite") {
		return
	}

	favorite := in.toModel(infra.NewID(infra.PrefixFavorite), userID)
	err := infra.DB.Omit(clause.Associations).Create(&favorite).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		infra.Fail(c, http.StatusConflict, "Already a favorite", nil)
		return
	}
	if err == nil {
		err = withProgression(infra.DB).First(&favorite, "id = ?", favorite.ID).Error
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save favorite", err)
		return
	}
	infra.OK(c, http.StatusCreated, "Favorite saved", toOut(favorite, userID))
}

func MoveFavoriteService(c *gin.Context) {
	id, ok := pathID(c, infra.PrefixFavorite)
	var in MoveInput
	if !ok || !bind(c, &in) || (*in.FolderID != "" && !ownsFolder(c, *in.FolderID)) {
		return
	}
	var folderID *string
	if *in.FolderID != "" {
		folderID = in.FolderID
	}
	respond(c, owned(c).Model(&Favorite{}).Where("id = ?", id).Update("folder_id", folderID), "Favorite moved", "Favorite not found")
}

func DeleteFavoriteService(c *gin.Context) {
	if id, ok := pathID(c, infra.PrefixFavorite); ok {
		respond(c, owned(c).Delete(&Favorite{}, "id = ?", id), "Favorite removed", "Favorite not found")
	}
}

func respond(c *gin.Context, res *gorm.DB, done, missing string) {
	switch {
	case res.Error != nil:
		infra.Fail(c, http.StatusInternalServerError, "Failed to update library", res.Error)
	case res.RowsAffected == 0:
		infra.Fail(c, http.StatusNotFound, missing, nil)
	default:
		infra.OK(c, http.StatusOK, done, nil)
	}
}
