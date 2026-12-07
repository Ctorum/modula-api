package progressions

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"modula-api/internal/chords"
)

const (
	maxChords  = 128
	maxNameLen = 1000
	maxCapo    = 7
)

type KeyDTO struct {
	Tonic int    `json:"tonic"`
	Mode  string `json:"mode"`
}

type FormDTO struct {
	Guitar []*int `json:"guitar,omitempty"`
	Piano  []*int `json:"piano,omitempty"`
}

type ProgressionInput struct {
	Name      string     `json:"name"`
	Chords    []string   `json:"chords"`
	Forms     []*FormDTO `json:"forms"`
	Key       *KeyDTO    `json:"key"`
	Capo      int        `json:"capo"`
	CreatedAt *time.Time `json:"created_at"`
	Public    *bool      `json:"public"`
}

func (in *ProgressionInput) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "" || utf8.RuneCountInString(in.Name) > maxNameLen:
		return errors.New("name must have between 1 and 1000 characters")
	case len(in.Chords) == 0 || len(in.Chords) > maxChords:
		return errors.New("chords must have between 1 and 128 items")
	case in.Capo < 0 || in.Capo > maxCapo:
		return errors.New("capo must be between 0 and 7")
	case in.Key != nil && (in.Key.Tonic < 0 || in.Key.Tonic > 11 || (in.Key.Mode != "major" && in.Key.Mode != "minor")):
		return errors.New("invalid key")
	}
	if len(in.Forms) != 0 && len(in.Forms) != len(in.Chords) {
		return errors.New("forms must have one item per chord")
	}
	for i, id := range in.Chords {
		chord, err := chords.ParseChordID(id)
		if err != nil {
			return err
		}
		if err := validateForm(chord, in.form(i), in.Capo); err != nil {
			return fmt.Errorf("forms[%d]: %w", i, err)
		}
	}
	return nil
}

func validateForm(chord chords.Chord, form FormDTO, capo int) error {
	if form.Guitar != nil {
		if err := chord.Transposed(-capo).ValidatePositions(chords.InstrumentGuitar, form.Guitar); err != nil {
			return err
		}
	}
	if form.Piano != nil {
		return chord.ValidatePositions(chords.InstrumentPiano, form.Piano)
	}
	return nil
}

func (in ProgressionInput) form(i int) FormDTO {
	if i < len(in.Forms) && in.Forms[i] != nil {
		return *in.Forms[i]
	}
	return FormDTO{}
}

func (in ProgressionInput) toModel(id, userID string) Progression {
	p := Progression{UserID: userID, Name: in.Name, Capo: in.Capo}
	p.ID = id
	if in.Key != nil {
		p.KeyTonic, p.KeyMode = &in.Key.Tonic, &in.Key.Mode
	}
	if in.CreatedAt != nil {
		p.CreatedAt = *in.CreatedAt
	}
	if in.Public != nil {
		p.Public = *in.Public
	}
	return p
}

func (in ProgressionInput) toChords(progressionID string) []ProgressionChord {
	out := make([]ProgressionChord, len(in.Chords))
	for i, chordID := range in.Chords {
		form := in.form(i)
		out[i] = ProgressionChord{ProgressionID: progressionID, Position: i, ChordID: chordID, GuitarPositions: form.Guitar, PianoPositions: form.Piano}
	}
	return out
}

type ProgressionOut struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Chords    []string   `json:"chords"`
	Forms     []*FormDTO `json:"forms"`
	Key       *KeyDTO    `json:"key"`
	Capo      int        `json:"capo"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Public    bool       `json:"public"`
}

type PublicProgressionOut struct {
	ProgressionOut
	Author string `json:"author"`
}

type PublicPageOut struct {
	Items []PublicProgressionOut `json:"items"`
	Total int64                  `json:"total"`
}

func ToPublicOut(p Progression) PublicProgressionOut {
	return PublicProgressionOut{ProgressionOut: toOut(p), Author: p.User.Name}
}

func (in ProgressionInput) updatedColumns() []string {
	columns := []string{"name", "key_tonic", "key_mode", "capo", "updated_at"}
	if in.Public != nil {
		columns = append(columns, "public")
	}
	return columns
}

func toOut(p Progression) ProgressionOut {
	out := ProgressionOut{ID: p.ID, Name: p.Name, Chords: make([]string, len(p.Chords)), Forms: make([]*FormDTO, len(p.Chords)), Capo: p.Capo, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, Public: p.Public}
	for i, c := range p.Chords {
		out.Chords[i] = c.ChordID
		if c.GuitarPositions != nil || c.PianoPositions != nil {
			out.Forms[i] = &FormDTO{Guitar: c.GuitarPositions, Piano: c.PianoPositions}
		}
	}
	if p.KeyTonic != nil && p.KeyMode != nil {
		out.Key = &KeyDTO{Tonic: *p.KeyTonic, Mode: *p.KeyMode}
	}
	return out
}
