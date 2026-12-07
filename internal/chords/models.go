package chords

import (
	"time"

	"modula-api/internal/auth"
	"modula-api/internal/infra"
)

type Chord struct {
	ID             string `json:"id" gorm:"primaryKey;type:text"`
	RootPitchClass int    `json:"root_pitch_class" gorm:"type:smallint;not null;uniqueIndex:idx_chords_identity;check:chk_chords_root,root_pitch_class BETWEEN 0 AND 11"`
	Quality        string `json:"quality" gorm:"not null;uniqueIndex:idx_chords_identity;check:chk_chords_quality,quality IN ('maj','min','dom7','maj7','min7','m7b5','dim','dim7','aug','sus2','sus4','6','m6','mMaj7','add9','9','m9','maj9')"`
	BassPitchClass int    `json:"bass_pitch_class" gorm:"type:smallint;not null;uniqueIndex:idx_chords_identity;check:chk_chords_bass,bass_pitch_class BETWEEN 0 AND 11"`
}

func (Chord) TableName() string { return "chords" }

type ChordVoicing struct {
	infra.TypeIDMixin
	ChordID      string     `json:"chord_id" gorm:"not null;uniqueIndex:chord_voicings_unique_active,where:status <> 'rejected'"`
	Chord        Chord      `json:"-" gorm:"foreignKey:ChordID;references:ID"`
	Instrument   string     `json:"instrument" gorm:"not null;uniqueIndex:chord_voicings_unique_active;check:chk_voicings_instrument,instrument IN ('piano','guitar')"`
	Positions    []*int     `json:"positions" gorm:"type:jsonb;serializer:json;not null;uniqueIndex:chord_voicings_unique_active;check:chk_voicings_positions,jsonb_typeof(positions) = 'array' AND (instrument <> 'guitar' OR jsonb_array_length(positions) = 6)"`
	Name         string     `json:"name" gorm:"not null;default:''"`
	Status       string     `json:"status" gorm:"not null;default:'pending';index;check:chk_voicings_status,status IN ('pending','approved','rejected')"`
	CreatedByID  *string    `json:"-" gorm:"index"`
	CreatedBy    *auth.User `json:"-" gorm:"foreignKey:CreatedByID;references:ID;constraint:OnDelete:SET NULL"`
	ReviewedByID *string    `json:"-"`
	ReviewedBy   *auth.User `json:"-" gorm:"foreignKey:ReviewedByID;references:ID;constraint:OnDelete:SET NULL"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
	ReviewNote   string     `json:"review_note" gorm:"not null;default:''"`
	infra.TimestampMixin
}

func (ChordVoicing) TableName() string { return "chord_voicings" }
