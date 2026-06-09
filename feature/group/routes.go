package group

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/server"
)

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	api.GET("/groups", handler.List)
	api.GET("/groups/:id", handler.GetByID)
	api.GET("/groups/:id/polls", handler.GetGroupPolls)

	auth := api.Group("").Use(server.AuthMiddleware(cfg))
	{
		auth.POST("/groups", handler.Create)
		auth.POST("/groups/:id/join", handler.Join)
		auth.POST("/groups/:id/leave", handler.Leave)
		auth.POST("/groups/:id/polls", handler.AddPoll)
		auth.DELETE("/groups/:id/polls/:poll_id", handler.RemovePoll)
		auth.GET("/groups/mine", handler.MyGroups)
		auth.DELETE("/groups/:id", handler.Delete)
	}
}
