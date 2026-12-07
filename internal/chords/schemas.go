package chords

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxNameLen = 40
	maxNoteLen = 300
)

type VoicingInput struct {
	ChordID    string `json:"chord_id"`
	Instrument string `json:"instrument"`
	Positions  []*int `json:"positions"`
	Name       string `json:"name"`
}

func (in *VoicingInput) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	if utf8.RuneCountInString(in.Name) > maxNameLen {
		return errors.New("name must have at most 40 characters")
	}
	chord, err := ParseChordID(in.ChordID)
	if err != nil {
		return err
	}
	return chord.ValidatePositions(in.Instrument, in.Positions)
}

type ReviewInput struct {
	Status string  `json:"status"`
	Note   *string `json:"note"`
}

func (in *ReviewInput) Validate() error {
	if in.Note != nil {
		trimmed := strings.TrimSpace(*in.Note)
		in.Note = &trimmed
	}
	switch {
	case !ValidStatus(in.Status):
		return errors.New("status must be pending, approved or rejected")
	case in.Note != nil && utf8.RuneCountInString(*in.Note) > maxNoteLen:
		return errors.New("note must have at most 300 characters")
	}
	return nil
}

func (in ReviewInput) changes(reviewerID string, at time.Time) map[string]any {
	out := map[string]any{"status": in.Status, "reviewed_by_id": reviewerID, "reviewed_at": at}
	if in.Note != nil {
		out["review_note"] = *in.Note
	}
	if in.Status == StatusPending {
		out["reviewed_by_id"], out["reviewed_at"] = nil, nil
	}
	return out
}

type CatalogEntryOut struct {
	ChordID    string `json:"chord_id"`
	Instrument string `json:"instrument"`
	Positions  []*int `json:"positions" gorm:"serializer:json"`
	Name       string `json:"name"`
}

type ReviewItemOut struct {
	ChordVoicing
	SubmittedBy string `json:"submitted_by"`
}

type ReviewPageOut struct {
	Items []ReviewItemOut `json:"items"`
	Total int64           `json:"total"`
}
