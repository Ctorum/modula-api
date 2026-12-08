package progressions

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"modula-api/internal/auth"
	"modula-api/internal/infra"
)

const (
	maxProgressions = 200
	publicPageSize  = 20
)

var errForeignID = errors.New("id belongs to another user")

func ListProgressionsService(c *gin.Context) {
	var found []Progression
	err := infra.DB.
		Preload("Chords", func(db *gorm.DB) *gorm.DB { return db.Order("position asc") }).
		Where("user_id = ?", c.GetString(auth.CtxUserID)).
		Order("created_at desc").
		Limit(maxProgressions).
		Find(&found).Error
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve progressions", err)
		return
	}
	out := make([]ProgressionOut, 0, len(found))
	for _, p := range found {
		out = append(out, toOut(p))
	}
	infra.OK(c, http.StatusOK, "Progressions retrieved successfully", out)
}

func ListPublicProgressionsService(c *gin.Context) {
	offset, err := strconv.Atoi(c.Query("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}
	others := func() *gorm.DB {
		return infra.DB.Model(&Progression{}).Where("public AND user_id <> ?", c.GetString(auth.CtxUserID))
	}
	var total int64
	var found []Progression
	err = others().Count(&total).Error
	if err == nil {
		err = others().
			Preload("User").
			Preload("Chords", func(db *gorm.DB) *gorm.DB { return db.Order("position asc") }).
			Order("updated_at desc, id").
			Limit(publicPageSize).
			Offset(offset).
			Find(&found).Error
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve progressions", err)
		return
	}
	items := make([]PublicProgressionOut, 0, len(found))
	for _, p := range found {
		items = append(items, ToPublicOut(p))
	}
	infra.OK(c, http.StatusOK, "Progressions retrieved successfully", PublicPageOut{Items: items, Total: total})
}

func CreateProgressionService(c *gin.Context) {
	save(c, infra.NewID(infra.PrefixProgression), http.StatusCreated)
}

func UpsertProgressionService(c *gin.Context) {
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixProgression); err != nil {
		infra.BadRequest(c, err)
		return
	}
	save(c, id, http.StatusOK)
}

func save(c *gin.Context, id string, status int) {
	userID := c.GetString(auth.CtxUserID)
	var in ProgressionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := in.Validate(); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if full, err := atLimit(userID, id); err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save progression", err)
		return
	} else if full {
		infra.Fail(c, http.StatusUnprocessableEntity, "Limit reached", nil)
		return
	}
	saved := in.toModel(id, userID)
	err := infra.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Omit(clause.Associations).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns(in.updatedColumns()),
			Where:     clause.Where{Exprs: []clause.Expression{clause.Eq{Column: clause.Column{Table: "progressions", Name: "user_id"}, Value: userID}}},
		}).Create(&saved)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errForeignID
		}
		if err := tx.Delete(&ProgressionChord{}, "progression_id = ?", id).Error; err != nil {
			return err
		}
		items := in.toChords(id)
		return tx.Omit(clause.Associations).Create(&items).Error
	})
	if errors.Is(err, errForeignID) {
		infra.Fail(c, http.StatusConflict, "This id belongs to another user", nil)
		return
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save progression", err)
		return
	}
	if err := infra.DB.Select("created_at", "updated_at", "public").First(&saved, "id = ?", id).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save progression", err)
		return
	}
	saved.Chords = in.toChords(id)
	infra.OK(c, status, "Progression saved successfully", toOut(saved))
}

func atLimit(userID, id string) (bool, error) {
	var stats struct {
		Total int64
		Owned bool
	}
	err := infra.DB.Model(&Progression{}).
		Select("count(*) AS total, coalesce(bool_or(id = ?), false) AS owned", id).
		Where("user_id = ?", userID).
		Scan(&stats).Error
	return !stats.Owned && stats.Total >= maxProgressions, err
}

func DeleteProgressionService(c *gin.Context) {
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixProgression); err != nil {
		infra.BadRequest(c, err)
		return
	}
	res := infra.DB.Where("user_id = ?", c.GetString(auth.CtxUserID)).Delete(&Progression{}, "id = ?", id)
	if res.Error != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to delete progression", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		infra.Fail(c, http.StatusNotFound, "Progression not found", nil)
		return
	}
	infra.OK(c, http.StatusOK, "Progression deleted", nil)
}
