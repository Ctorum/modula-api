package chords

const (
	InstrumentPiano  = "piano"
	InstrumentGuitar = "guitar"
)

const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
)

const pitchClasses = 12

var qualityIntervals = map[string][]int{
	"maj":   {0, 4, 7},
	"min":   {0, 3, 7},
	"dom7":  {0, 4, 7, 10},
	"maj7":  {0, 4, 7, 11},
	"min7":  {0, 3, 7, 10},
	"m7b5":  {0, 3, 6, 10},
	"dim":   {0, 3, 6},
	"dim7":  {0, 3, 6, 9},
	"aug":   {0, 4, 8},
	"sus2":  {0, 2, 7},
	"sus4":  {0, 5, 7},
	"6":     {0, 4, 7, 9},
	"m6":    {0, 3, 7, 9},
	"mMaj7": {0, 3, 7, 11},
	"add9":  {0, 4, 7, 14},
	"9":     {0, 4, 7, 10, 14},
	"m9":    {0, 3, 7, 10, 14},
	"maj9":  {0, 4, 7, 11, 14},
}

func ValidInstrument(v string) bool {
	return v == InstrumentPiano || v == InstrumentGuitar
}

func ValidStatus(v string) bool {
	return v == StatusPending || v == StatusApproved || v == StatusRejected
}
