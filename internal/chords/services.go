package chords

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"modula-api/internal/auth"
	"modula-api/internal/infra"
)

const (
	defaultPageSize  = 24
	maxPageSize      = 100
	maxPendingByUser = 50
)

func ListCatalogService(c *gin.Context) {
	out := []CatalogEntryOut{}
	err := infra.DB.Model(&ChordVoicing{}).
		Where("status = ?", StatusApproved).
		Order("id asc").
		Find(&out).Error
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve voicings", err)
		return
	}
	infra.OK(c, http.StatusOK, "Voicings retrieved successfully", out)
}

func ListOwnVoicingsService(c *gin.Context) {
	out := []ChordVoicing{}
	err := infra.DB.Where("created_by_id = ?", c.GetString(auth.CtxUserID)).Order("id desc").Limit(maxPageSize).Find(&out).Error
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve voicings", err)
		return
	}
	infra.OK(c, http.StatusOK, "Voicings retrieved successfully", out)
}

func CreateVoicingService(c *gin.Context) {
	userID := c.GetString(auth.CtxUserID)
	var in VoicingInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := in.Validate(); err != nil {
		infra.BadRequest(c, err)
		return
	}

	var pending int64
	if err := infra.DB.Model(&ChordVoicing{}).Where("created_by_id = ? AND status = ?", userID, StatusPending).Count(&pending).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save voicing", err)
		return
	}
	if pending >= maxPendingByUser {
		infra.Fail(c, http.StatusTooManyRequests, "Too many voicings waiting for review", nil)
		return
	}

	voicing := ChordVoicing{
		TypeIDMixin: infra.TypeIDMixin{ID: infra.NewID(infra.PrefixVoicing)},
		ChordID:     in.ChordID,
		Instrument:  in.Instrument,
		Positions:   in.Positions,
		Name:        in.Name,
		Status:      StatusPending,
		CreatedByID: &userID,
	}
	err := infra.DB.Create(&voicing).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		infra.Fail(c, http.StatusConflict, "This voicing already exists", nil)
		return
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to save voicing", err)
		return
	}
	infra.OK(c, http.StatusCreated, "Voicing sent for review", voicing)
}

func DeleteVoicingService(c *gin.Context) {
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixVoicing); err != nil {
		infra.BadRequest(c, err)
		return
	}
	res := infra.DB.
		Where("created_by_id = ? AND status <> ?", c.GetString(auth.CtxUserID), StatusApproved).
		Delete(&ChordVoicing{}, "id = ?", id)
	if res.Error != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to delete voicing", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		infra.Fail(c, http.StatusNotFound, "Voicing not found", nil)
		return
	}
	infra.OK(c, http.StatusOK, "Voicing deleted", nil)
}

func ListReviewService(c *gin.Context) {
	status := c.DefaultQuery("status", StatusPending)
	instrument := c.Query("instrument")
	if !ValidStatus(status) || (instrument != "" && !ValidInstrument(instrument)) {
		infra.BadRequest(c, errors.New("invalid status or instrument"))
		return
	}
	limit, offset := pagination(c.Query("limit"), c.Query("offset"))

	filtered := func() *gorm.DB {
		q := infra.DB.Model(&ChordVoicing{}).Where("status = ?", status)
		if instrument != "" {
			q = q.Where("instrument = ?", instrument)
		}
		return q
	}
	var total int64
	if err := filtered().Count(&total).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve review queue", err)
		return
	}
	var voicings []ChordVoicing
	if err := filtered().Preload("CreatedBy").Order("id asc").Limit(limit).Offset(offset).Find(&voicings).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve review queue", err)
		return
	}
	items := make([]ReviewItemOut, 0, len(voicings))
	for _, v := range voicings {
		item := ReviewItemOut{ChordVoicing: v}
		if v.CreatedBy != nil {
			item.SubmittedBy = v.CreatedBy.Email
		}
		items = append(items, item)
	}
	infra.OK(c, http.StatusOK, "Review queue retrieved successfully", ReviewPageOut{Items: items, Total: total})
}

func ReviewVoicingService(c *gin.Context) {
	id := c.Param("id")
	if err := infra.ValidateTypeID(id, infra.PrefixVoicing); err != nil {
		infra.BadRequest(c, err)
		return
	}
	var in ReviewInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := in.Validate(); err != nil {
		infra.BadRequest(c, err)
		return
	}
	res := infra.DB.Model(&ChordVoicing{}).Where("id = ?", id).Updates(in.changes(c.GetString(auth.CtxUserID), time.Now()))
	if errors.Is(res.Error, gorm.ErrDuplicatedKey) {
		infra.Fail(c, http.StatusConflict, "An identical voicing is already active", nil)
		return
	}
	if res.Error != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to review voicing", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		infra.Fail(c, http.StatusNotFound, "Voicing not found", nil)
		return
	}
	infra.OK(c, http.StatusOK, "Voicing reviewed", nil)
}

func pagination(limitText, offsetText string) (int, int) {
	limit, err := strconv.Atoi(limitText)
	if err != nil || limit <= 0 {
		limit = defaultPageSize
	}
	offset, err := strconv.Atoi(offsetText)
	if err != nil || offset < 0 {
		offset = 0
	}
	return min(limit, maxPageSize), offset
}
