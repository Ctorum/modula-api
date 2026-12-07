package progressions

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"modula-api/internal/auth"
	"modula-api/internal/infra"
)

const maxListed = 200

var errForeignID = errors.New("id belongs to another user")

func ListProgressionsService(c *gin.Context) {
	var found []Progression
	err := infra.DB.
		Preload("Chords", func(db *gorm.DB) *gorm.DB { return db.Order("position asc") }).
		Where("user_id = ?", c.GetString(auth.CtxUserID)).
		Order("created_at desc").
		Limit(maxListed).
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
	saved := in.toModel(id, userID)
	err := infra.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Omit(clause.Associations).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "key_tonic", "key_mode", "capo", "updated_at"}),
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
	saved.Chords = in.toChords(id)
	infra.OK(c, status, "Progression saved successfully", toOut(saved))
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
