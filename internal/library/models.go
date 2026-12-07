package library

import (
	"modula-api/internal/auth"
	"modula-api/internal/chords"
	"modula-api/internal/infra"
	"modula-api/internal/progressions"
)

const (
	KindChord       = "chord"
	KindProgression = "progression"
)

type Folder struct {
	infra.TypeIDMixin
	UserID string    `json:"-" gorm:"not null;uniqueIndex:uq_folders_name,priority:1"`
	User   auth.User `json:"-" gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	Name   string    `json:"name" gorm:"not null;uniqueIndex:uq_folders_name,priority:2"`
	infra.TimestampMixin
}

func (Folder) TableName() string { return "folders" }

type Favorite struct {
	infra.TypeIDMixin
	UserID        string                    `json:"-" gorm:"not null;index;uniqueIndex:uq_favorites_chord,priority:1,where:kind = 'chord';uniqueIndex:uq_favorites_progression,priority:1,where:kind = 'progression'"`
	User          auth.User                 `json:"-" gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	Kind          string                    `json:"kind" gorm:"not null;check:chk_favorites_kind,(kind = 'chord' AND chord_id IS NOT NULL AND instrument IS NOT NULL AND progression_id IS NULL) OR (kind = 'progression' AND progression_id IS NOT NULL AND chord_id IS NULL)"`
	FolderID      *string                   `json:"folder_id" gorm:"index"`
	Folder        *Folder                   `json:"-" gorm:"foreignKey:FolderID;references:ID;constraint:OnDelete:SET NULL"`
	ChordID       *string                   `json:"chord_id,omitempty" gorm:"uniqueIndex:uq_favorites_chord,priority:2"`
	Chord         *chords.Chord             `json:"-" gorm:"foreignKey:ChordID;references:ID"`
	Instrument    *string                   `json:"instrument,omitempty" gorm:"uniqueIndex:uq_favorites_chord,priority:3"`
	Positions     []*int                    `json:"positions,omitempty" gorm:"type:jsonb;serializer:json;uniqueIndex:uq_favorites_chord,priority:4"`
	Capo          int                       `json:"capo" gorm:"type:smallint;not null;default:0;uniqueIndex:uq_favorites_chord,priority:5"`
	ProgressionID *string                   `json:"progression_id,omitempty" gorm:"uniqueIndex:uq_favorites_progression,priority:2"`
	Progression   *progressions.Progression `json:"-" gorm:"foreignKey:ProgressionID;references:ID;constraint:OnDelete:CASCADE"`
	infra.TimestampMixin
}

func (Favorite) TableName() string { return "favorites" }
