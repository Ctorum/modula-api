package progressions

import (
	"modula-api/internal/auth"
	"modula-api/internal/chords"
	"modula-api/internal/infra"
)

type Progression struct {
	infra.TypeIDMixin
	UserID   string             `json:"-" gorm:"not null;index"`
	User     auth.User          `json:"-" gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	Name     string             `json:"name" gorm:"not null"`
	KeyTonic *int               `json:"key_tonic" gorm:"type:smallint;check:chk_progressions_tonic,key_tonic BETWEEN 0 AND 11"`
	KeyMode  *string            `json:"key_mode" gorm:"type:text;check:chk_progressions_mode,key_mode IN ('major','minor') AND (key_tonic IS NULL) = (key_mode IS NULL)"`
	Capo     int                `json:"capo" gorm:"type:smallint;not null;default:0;check:chk_progressions_capo,capo BETWEEN 0 AND 7"`
	Chords   []ProgressionChord `json:"-" gorm:"foreignKey:ProgressionID;references:ID;constraint:OnDelete:CASCADE"`
	Public   bool               `json:"public" gorm:"not null;default:false;index"`
	infra.TimestampMixin
}

func (Progression) TableName() string { return "progressions" }

type ProgressionChord struct {
	ProgressionID   string       `gorm:"primaryKey;type:text"`
	Position        int          `gorm:"primaryKey;autoIncrement:false;type:smallint;check:chk_progression_chords_position,position >= 0"`
	ChordID         string       `gorm:"not null"`
	Chord           chords.Chord `gorm:"foreignKey:ChordID;references:ID"`
	GuitarPositions []*int       `gorm:"type:jsonb;serializer:json"`
	PianoPositions  []*int       `gorm:"type:jsonb;serializer:json"`
}

func (ProgressionChord) TableName() string { return "progression_chords" }
