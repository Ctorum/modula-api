package progressions

import "github.com/gin-gonic/gin"

func ProgressionRoutes(r *gin.RouterGroup) {
	r.GET("", ListProgressionsService)
	r.GET("/public", ListPublicProgressionsService)
	r.POST("", CreateProgressionService)
	r.PUT("/:id", UpsertProgressionService)
	r.DELETE("/:id", DeleteProgressionService)
}
