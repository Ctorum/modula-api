package library

import "github.com/gin-gonic/gin"

func LibraryRoutes(r *gin.RouterGroup) {
	r.GET("/library", GetLibraryService)
	r.POST("/folders", CreateFolderService)
	r.PATCH("/folders/:id", RenameFolderService)
	r.DELETE("/folders/:id", DeleteFolderService)
	r.POST("/favorites", CreateFavoriteService)
	r.PATCH("/favorites/:id", MoveFavoriteService)
	r.DELETE("/favorites/:id", DeleteFavoriteService)
}
