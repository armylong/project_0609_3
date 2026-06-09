package user

import (
	"net/http"

	"github.com/gin-gonic/gin"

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

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := validator.Validate(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	user, err := h.svc.Register(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(c, user)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	result, err := h.svc.Login(&req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, 401, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *Handler) GetProfile(c *gin.Context) {
	userID := server.GetUserID(c)
	user, err := h.svc.GetProfile(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, user)
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	user, err := h.svc.UpdateProfile(userID, &req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, user)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	if err := h.svc.ChangePassword(userID, &req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) List(c *gin.Context) {
	keyword := c.Query("keyword")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	users, total, err := h.svc.List(keyword, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, users, total, page, pageSize)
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
