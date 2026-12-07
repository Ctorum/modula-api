package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"modula-api/internal/auth"
	"modula-api/internal/chords"
	"modula-api/internal/infra"
	"modula-api/internal/library"
	"modula-api/internal/progressions"
)

func SetupRoutes(r *gin.RouterGroup) {
	auth.AuthRoutes(r.Group("/auth"))
	chords.VoicingRoutes(r.Group("/voicings"))
	chords.ReviewRoutes(r.Group("/review/voicings", auth.RequireAuth(), auth.RequireReviewer()))
	progressions.ProgressionRoutes(r.Group("/progressions", auth.RequireAuth()))
	library.LibraryRoutes(r.Group("", auth.RequireAuth()))

	r.GET("/health", getHealth)
}

func Migrate() {
	if err := infra.DB.Exec("CREATE SCHEMA IF NOT EXISTS " + infra.Schema).Error; err != nil {
		panic(err)
	}
	if err := infra.DB.AutoMigrate(
		&auth.User{},
		&chords.Chord{}, &chords.ChordVoicing{},
		&progressions.Progression{}, &progressions.ProgressionChord{},
		&library.Folder{}, &library.Favorite{},
	); err != nil {
		panic(err)
	}
}

func getHealth(c *gin.Context) {
	if err := infra.DBInterface.Ping(); err != nil {
		infra.Fail(c, http.StatusServiceUnavailable, "Database unreachable", err)
		return
	}
	infra.OK(c, http.StatusOK, "Service healthy", gin.H{"version": "0.0.1"})
}
