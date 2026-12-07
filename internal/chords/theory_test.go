package chords

import (
	"testing"
	"time"
)

func frets(values ...int) []*int {
	out := make([]*int, len(values))
	for i, v := range values {
		if v >= 0 {
			out[i] = &v
		}
	}
	return out
}

func TestParseChordID(t *testing.T) {
	for _, id := range []string{"0:maj", "11:m7b5", "0:dom7/7", "9:6"} {
		if _, err := ParseChordID(id); err != nil {
			t.Errorf("%q rejected: %v", id, err)
		}
	}
	for _, id := range []string{"", "maj", "12:maj", "-1:maj", "0:13", "0:maj/0", "0:maj/12", "00:maj", "0:maj/"} {
		if _, err := ParseChordID(id); err == nil {
			t.Errorf("%q should be invalid", id)
		}
	}
}

func TestValidatePositions(t *testing.T) {
	c, _ := ParseChordID("0:maj")
	valid := map[string][]*int{
		InstrumentGuitar: frets(-1, 3, 2, 0, 1, 0),
		InstrumentPiano:  frets(48, 52, 55),
	}
	for instrument, positions := range valid {
		if err := c.ValidatePositions(instrument, positions); err != nil {
			t.Errorf("%s rejected: %v", instrument, err)
		}
	}
	invalid := []struct {
		name, instrument string
		positions        []*int
	}{
		{"five strings", InstrumentGuitar, frets(-1, 3, 2, 0, 1)},
		{"two sounding", InstrumentGuitar, frets(-1, 3, 2, -1, -1, -1)},
		{"wrong bass", InstrumentGuitar, frets(0, 3, 2, 0, 1, 0)},
		{"foreign note", InstrumentGuitar, frets(-1, 3, 3, 0, 1, 0)},
		{"out of keyboard", InstrumentPiano, frets(36, 40, 43)},
		{"unordered", InstrumentPiano, frets(52, 48, 55)},
		{"unknown instrument", "banjo", frets(48, 52, 55)},
	}
	for _, tc := range invalid {
		if c.ValidatePositions(tc.instrument, tc.positions) == nil {
			t.Errorf("%s should be invalid", tc.name)
		}
	}
}

func TestSeedShapesAreValid(t *testing.T) {
	shapes, err := loadGuitarShapes()
	if err != nil {
		t.Fatal(err)
	}
	for id, list := range shapes {
		c, err := ParseChordID(id)
		if err != nil {
			t.Errorf("%q: %v", id, err)
			continue
		}
		for _, positions := range list {
			if err := c.ValidatePositions(InstrumentGuitar, positions); err != nil {
				t.Errorf("%s: %v", id, err)
			}
		}
	}
}

func TestReviewBackToPendingClearsReviewer(t *testing.T) {
	for _, status := range []string{StatusPending, StatusApproved, StatusRejected} {
		in := ReviewInput{Status: status}
		if err := in.Validate(); err != nil {
			t.Fatalf("%s rejected: %v", status, err)
		}
		cleared := in.changes("usr_x", time.Now())["reviewed_by_id"] == nil
		if cleared != (status == StatusPending) {
			t.Errorf("%s: reviewer cleared = %v", status, cleared)
		}
	}
	omitted := ReviewInput{Status: StatusRejected}
	if _, touched := omitted.changes("usr_x", time.Now())["review_note"]; touched {
		t.Error("omitted note must keep the stored one")
	}
	empty := ""
	cleared := ReviewInput{Status: StatusRejected, Note: &empty}
	if cleared.changes("usr_x", time.Now())["review_note"] != "" {
		t.Error("explicit empty note must clear it")
	}
	unknown := ReviewInput{Status: "other"}
	if unknown.Validate() == nil {
		t.Error("unknown status should be invalid")
	}
}
