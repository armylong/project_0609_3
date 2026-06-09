package template

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/server"
)

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	svc := NewService(store, cfg)
	handler := NewHandler(svc)

	api.GET("/templates", handler.List)
	api.GET("/templates/categories", handler.GetCategories)
	api.GET("/templates/:id", handler.GetByID)
	api.POST("/templates/:id/use", handler.UseTemplate)

	auth := api.Group("").Use(server.AuthMiddleware(cfg))
	{
		auth.POST("/templates", handler.Create)
		auth.PUT("/templates/:id", handler.Update)
		auth.DELETE("/templates/:id", handler.Delete)
		auth.GET("/templates/mine", handler.GetMyTemplates)
	}
}
