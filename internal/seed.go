package api

import (
	"log"
	"os"
	"strings"

	"modula-api/internal/auth"
	"modula-api/internal/chords"
)

func Seed() {
	if err := chords.SeedChords(); err != nil {
		log.Fatalf("Seed: chords failed: %v", err)
	}
	if err := chords.SeedGuitarVoicings(); err != nil {
		log.Fatalf("Seed: guitar voicings failed: %v", err)
	}
	if err := auth.PromoteReviewers(reviewerEmails()); err != nil {
		log.Fatalf("Seed: reviewer promotion failed: %v", err)
	}
}

func reviewerEmails() []string {
	var out []string
	for _, e := range strings.Split(os.Getenv("REVIEWER_EMAILS"), ",") {
		if e = strings.ToLower(strings.TrimSpace(e)); e != "" {
			out = append(out, e)
		}
	}
	return out
}
