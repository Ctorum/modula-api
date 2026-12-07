package chords

import (
	_ "embed"
	"encoding/json"
	"maps"
	"slices"

	"gorm.io/gorm/clause"
	"modula-api/internal/infra"
)

//go:embed guitar_shapes.json
var guitarShapesJSON []byte

const seedBatchSize = 500

func loadGuitarShapes() (map[string][][]*int, error) {
	var shapes map[string][][]*int
	err := json.Unmarshal(guitarShapesJSON, &shapes)
	return shapes, err
}

func allChords() []Chord {
	var out []Chord
	for _, quality := range slices.Sorted(maps.Keys(qualityIntervals)) {
		for root := range pitchClasses {
			for bass := range pitchClasses {
				out = append(out, Chord{ID: ChordID(root, quality, bass), RootPitchClass: root, Quality: quality, BassPitchClass: bass})
			}
		}
	}
	return out
}

func SeedChords() error {
	chords := allChords()
	return infra.DB.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&chords, seedBatchSize).Error
}

func SeedGuitarVoicings() error {
	var count int64
	if err := infra.DB.Model(&ChordVoicing{}).Where("created_by_id IS NULL AND instrument = ?", InstrumentGuitar).Count(&count).Error; err != nil || count > 0 {
		return err
	}
	shapes, err := loadGuitarShapes()
	if err != nil {
		return err
	}
	var voicings []ChordVoicing
	for _, chordID := range slices.Sorted(maps.Keys(shapes)) {
		for _, positions := range shapes[chordID] {
			voicings = append(voicings, ChordVoicing{
				TypeIDMixin: infra.TypeIDMixin{ID: infra.NewID(infra.PrefixVoicing)},
				ChordID:     chordID,
				Instrument:  InstrumentGuitar,
				Positions:   positions,
				Status:      StatusApproved,
			})
		}
	}
	return infra.DB.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&voicings, seedBatchSize).Error
}
