package chords

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	maxFret          = 24
	minSounding      = 3
	lowestPianoMidi  = 48
	highestPianoMidi = 71
	maxPianoNotes    = 10
)

var guitarTuning = []int{40, 45, 50, 55, 59, 64}

func ChordID(root int, quality string, bass int) string {
	id := fmt.Sprintf("%d:%s", root, quality)
	if bass != root {
		id += "/" + strconv.Itoa(bass)
	}
	return id
}

func ParseChordID(id string) (Chord, error) {
	invalid := errors.New("invalid chord_id")
	rootText, rest, found := strings.Cut(id, ":")
	if !found {
		return Chord{}, invalid
	}
	quality, bassText, slash := strings.Cut(rest, "/")
	root, err := strconv.Atoi(rootText)
	if err != nil {
		return Chord{}, invalid
	}
	bass := root
	if slash {
		if bass, err = strconv.Atoi(bassText); err != nil {
			return Chord{}, invalid
		}
	}
	_, known := qualityIntervals[quality]
	if !known || root < 0 || root >= pitchClasses || bass < 0 || bass >= pitchClasses || ChordID(root, quality, bass) != id {
		return Chord{}, invalid
	}
	return Chord{ID: id, RootPitchClass: root, Quality: quality, BassPitchClass: bass}, nil
}

func (c Chord) Transposed(semitones int) Chord {
	shift := func(pc int) int { return ((pc+semitones)%pitchClasses + pitchClasses) % pitchClasses }
	root, bass := shift(c.RootPitchClass), shift(c.BassPitchClass)
	return Chord{ID: ChordID(root, c.Quality, bass), RootPitchClass: root, Quality: c.Quality, BassPitchClass: bass}
}

func (c Chord) allows(midi int) bool {
	pc := midi % pitchClasses
	if pc == c.BassPitchClass {
		return true
	}
	return slices.ContainsFunc(qualityIntervals[c.Quality], func(interval int) bool {
		return (c.RootPitchClass+interval)%pitchClasses == pc
	})
}

func (c Chord) ValidatePositions(instrument string, positions []*int) error {
	switch instrument {
	case InstrumentGuitar:
		return c.validateGuitar(positions)
	case InstrumentPiano:
		return c.validatePiano(positions)
	}
	return errors.New("instrument must be piano or guitar")
}

func (c Chord) validateGuitar(frets []*int) error {
	if len(frets) != len(guitarTuning) {
		return errors.New("guitar positions must have 6 strings")
	}
	var midis []int
	for i, fret := range frets {
		if fret == nil {
			continue
		}
		if *fret < 0 || *fret > maxFret {
			return fmt.Errorf("fret must be between 0 and %d", maxFret)
		}
		midis = append(midis, guitarTuning[i]+*fret)
	}
	if len(midis) < minSounding {
		return errors.New("at least 3 strings must sound")
	}
	if slices.Min(midis)%pitchClasses != c.BassPitchClass {
		return errors.New("lowest note must be the chord bass")
	}
	return c.validateNotes(midis)
}

func (c Chord) validatePiano(positions []*int) error {
	if len(positions) < minSounding || len(positions) > maxPianoNotes {
		return errors.New("piano positions must have between 3 and 10 notes")
	}
	var midis []int
	for _, p := range positions {
		if p == nil || *p < lowestPianoMidi || *p > highestPianoMidi {
			return fmt.Errorf("piano notes must be MIDI numbers between %d and %d", lowestPianoMidi, highestPianoMidi)
		}
		if len(midis) > 0 && *p <= midis[len(midis)-1] {
			return errors.New("piano notes must be unique and in ascending order")
		}
		midis = append(midis, *p)
	}
	if c.BassPitchClass != c.RootPitchClass && midis[0]%pitchClasses != c.BassPitchClass {
		return errors.New("lowest note must be the chord bass")
	}
	return c.validateNotes(midis)
}

func (c Chord) validateNotes(midis []int) error {
	for _, m := range midis {
		if !c.allows(m) {
			return errors.New("positions contain a note outside the chord")
		}
	}
	return nil
}
