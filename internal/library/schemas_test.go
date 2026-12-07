package library

import (
	"testing"

	"modula-api/internal/infra"
	"modula-api/internal/progressions"
)

func positions(values ...int) []*int {
	out := make([]*int, len(values))
	for i := range values {
		out[i] = &values[i]
	}
	return out
}

func TestFavoriteValidation(t *testing.T) {
	piano := FavoriteInput{Kind: KindChord, ChordID: "0:maj", Instrument: "piano", Positions: positions(48, 52, 55), Capo: 5}
	if err := piano.Validate(); err != nil || piano.Capo != 0 {
		t.Fatalf("piano favorite: err=%v capo=%d", err, piano.Capo)
	}
	invalid := []FavoriteInput{
		{Kind: "other"},
		{Kind: KindChord, ChordID: "0:maj", Instrument: "piano"},
		{Kind: KindChord, ChordID: "0:maj", Instrument: "piano", Positions: positions(49, 52, 55)},
		{Kind: KindProgression, ProgressionID: infra.NewID(infra.PrefixFolder)},
	}
	for i, in := range invalid {
		if in.Validate() == nil {
			t.Errorf("case %d should be invalid", i)
		}
	}
}

func TestPrivateProgressionOfOthersIsHidden(t *testing.T) {
	progression := &progressions.Progression{UserID: "usr_owner", Name: "secret"}
	favorite := Favorite{Kind: KindProgression, Progression: progression}
	if toOut(favorite, "usr_other").Progression != nil {
		t.Error("private progression leaked")
	}
	if toOut(favorite, "usr_owner").Progression == nil {
		t.Error("owner must see it")
	}
	progression.Public = true
	if toOut(favorite, "usr_other").Progression == nil {
		t.Error("public progression must be visible")
	}
}
