package user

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

	api.POST("/auth/register", handler.Register)
	api.POST("/auth/login", handler.Login)

	auth := api.Group("").Use(server.AuthMiddleware(cfg))
	{
		auth.GET("/auth/profile", handler.GetProfile)
		auth.PUT("/auth/profile", handler.UpdateProfile)
		auth.PUT("/auth/password", handler.ChangePassword)
	}

	admin := api.Group("/admin").Use(server.AuthMiddleware(cfg), server.AdminOnly())
	{
		admin.GET("/users", handler.List)
		admin.PUT("/users/:id/status", handler.UpdateStatus)
	}
}
