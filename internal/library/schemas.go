package library

import (
	"errors"
	"strings"
	"unicode/utf8"

	"modula-api/internal/chords"
	"modula-api/internal/infra"
	"modula-api/internal/progressions"
)

const (
	maxFolderNameLen = 60
	maxCapo          = 7
)

type FolderInput struct {
	Name string `json:"name"`
}

func (in *FolderInput) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > maxFolderNameLen {
		return errors.New("name must have between 1 and 60 characters")
	}
	return nil
}

type FavoriteInput struct {
	Kind          string `json:"kind"`
	ChordID       string `json:"chord_id"`
	Instrument    string `json:"instrument"`
	Positions     []*int `json:"positions"`
	Capo          int    `json:"capo"`
	ProgressionID string `json:"progression_id"`
	FolderID      string `json:"folder_id"`
}

func (in *FavoriteInput) Validate() error {
	if in.FolderID != "" {
		if err := infra.ValidateTypeID(in.FolderID, infra.PrefixFolder); err != nil {
			return err
		}
	}
	switch in.Kind {
	case KindProgression:
		return infra.ValidateTypeID(in.ProgressionID, infra.PrefixProgression)
	case KindChord:
		return in.validateChord()
	}
	return errors.New("kind must be chord or progression")
}

func (in *FavoriteInput) validateChord() error {
	chord, err := chords.ParseChordID(in.ChordID)
	if err != nil {
		return err
	}
	if in.Instrument != chords.InstrumentGuitar {
		in.Capo = 0
	}
	if in.Capo < 0 || in.Capo > maxCapo {
		return errors.New("capo must be between 0 and 7")
	}
	return chord.Transposed(-in.Capo).ValidatePositions(in.Instrument, in.Positions)
}

func (in FavoriteInput) toModel(id, userID string) Favorite {
	f := Favorite{UserID: userID, Kind: in.Kind}
	f.ID = id
	if in.FolderID != "" {
		f.FolderID = &in.FolderID
	}
	if in.Kind == KindProgression {
		f.ProgressionID = &in.ProgressionID
		return f
	}
	f.ChordID, f.Instrument, f.Positions, f.Capo = &in.ChordID, &in.Instrument, in.Positions, in.Capo
	return f
}

type MoveInput struct {
	FolderID *string `json:"folder_id"`
}

func (in MoveInput) Validate() error {
	if in.FolderID == nil {
		return errors.New("folder_id is required, empty to remove from folders")
	}
	if *in.FolderID == "" {
		return nil
	}
	return infra.ValidateTypeID(*in.FolderID, infra.PrefixFolder)
}

type FavoriteOut struct {
	Favorite
	Progression *progressions.PublicProgressionOut `json:"progression,omitempty"`
	Mine        bool                               `json:"mine"`
}

type LibraryOut struct {
	Folders   []Folder      `json:"folders"`
	Favorites []FavoriteOut `json:"favorites"`
}

func toOut(f Favorite, userID string) FavoriteOut {
	out := FavoriteOut{Favorite: f, Mine: f.Kind == KindChord}
	if p := f.Progression; p != nil {
		out.Mine = p.UserID == userID
		if out.Mine || p.Public {
			shared := progressions.ToPublicOut(*p)
			out.Progression = &shared
		}
	}
	return out
}
