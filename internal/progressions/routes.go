package progressions

import "github.com/gin-gonic/gin"

func ProgressionRoutes(r *gin.RouterGroup) {
	r.GET("", ListProgressionsService)
	r.POST("", CreateProgressionService)
	r.PUT("/:id", UpsertProgressionService)
	r.DELETE("/:id", DeleteProgressionService)
}
