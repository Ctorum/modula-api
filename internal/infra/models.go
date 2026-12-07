package infra

import (
	"fmt"
	"time"

	"go.jetify.com/typeid/v2"
)

const (
	PrefixUser        = "usr"
	PrefixVoicing     = "voic"
	PrefixProgression = "prog"
	PrefixFolder      = "fold"
	PrefixFavorite    = "fav"
)

type TimestampMixin struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TypeIDMixin struct {
	ID string `json:"id" gorm:"primaryKey;type:text"`
}

func NewID(prefix string) string {
	return typeid.MustGenerate(prefix).String()
}

func ValidateTypeID(id, prefix string) error {
	tid, err := typeid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid id: %w", err)
	}
	if tid.Prefix() != prefix || !tid.HasSuffix() {
		return fmt.Errorf("id must be a TypeID with prefix %q", prefix)
	}
	return nil
}
