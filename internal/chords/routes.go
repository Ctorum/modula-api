package chords

import (
	"github.com/gin-gonic/gin"
	"modula-api/internal/auth"
)

func VoicingRoutes(r *gin.RouterGroup) {
	r.GET("", ListCatalogService)
	r.GET("/mine", auth.RequireAuth(), ListOwnVoicingsService)
	r.POST("", auth.RequireAuth(), CreateVoicingService)
	r.DELETE("/:id", auth.RequireAuth(), DeleteVoicingService)
}

func ReviewRoutes(r *gin.RouterGroup) {
	r.GET("", ListReviewService)
	r.PATCH("/:id", ReviewVoicingService)
}
