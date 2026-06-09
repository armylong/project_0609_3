package template

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c *gin.Context) {
	category := c.Query("category")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	templates, total, err := h.svc.List(category, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, templates, total, page, pageSize)
}

func (h *Handler) GetByID(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	t, err := h.svc.GetByID(id)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.Success(c, t)
}

func (h *Handler) UseTemplate(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	t, err := h.svc.UseTemplate(id)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.Success(c, t)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	t, err := h.svc.Create(userID, &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(c, t)
}

func (h *Handler) Update(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	t, err := h.svc.Update(id, userID, &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, t)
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

func (h *Handler) GetMyTemplates(c *gin.Context) {
	userID := server.GetUserID(c)
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	templates, total, err := h.svc.GetMyTemplates(userID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, templates, total, page, pageSize)
}

func (h *Handler) GetCategories(c *gin.Context) {
	categories, err := h.svc.GetCategories()
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, categories)
}
