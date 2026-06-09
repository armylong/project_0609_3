package poll

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
	"voting-system_zzl/core/validator"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(c *gin.Context) {
	var req CreatePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := validator.Validate(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	userID := server.GetUserID(c)
	poll, err := h.svc.Create(userID, &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(c, poll)
}

func (h *Handler) GetByID(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)
	poll, err := h.svc.GetByID(id, userID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.Success(c, poll)
}

func (h *Handler) Update(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	var req UpdatePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	poll, err := h.svc.Update(id, userID, &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, poll)
}

func (h *Handler) Delete(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)
	role := server.GetRole(c)
	if err := h.svc.Delete(id, userID, role); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) List(c *gin.Context) {
	filter := &PollListFilter{
		Keyword:  c.Query("keyword"),
		SortBy:   c.Query("sort"),
		Page:     server.GetQueryInt(c, "page", 1),
		PageSize: server.GetQueryInt(c, "page_size", 20),
		Status:   server.GetQueryInt(c, "status", 1),
	}
	if tagID := server.GetQueryInt(c, "tag_id", 0); tagID > 0 {
		filter.TagID = int64(tagID)
	}
	if userID := server.GetQueryInt(c, "user_id", 0); userID > 0 {
		filter.UserID = int64(userID)
	}

	polls, total, err := h.svc.List(filter)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, polls, total, filter.Page, filter.PageSize)
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	status := server.GetQueryInt(c, "status", 0)
	if err := h.svc.UpdateStatus(id, status); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	svc := NewService(store, cfg)
	handler := NewHandler(svc)

	api.GET("/polls", handler.List)
	api.GET("/polls/:id", handler.GetByID)

	auth := api.Group("").Use(server.AuthMiddleware(cfg))
	{
		auth.POST("/polls", handler.Create)
		auth.PUT("/polls/:id", handler.Update)
		auth.DELETE("/polls/:id", handler.Delete)
	}

	admin := api.Group("/admin/polls").Use(server.AuthMiddleware(cfg), server.AdminOnly())
	{
		admin.PUT("/:id/status", handler.UpdateStatus)
	}
}
