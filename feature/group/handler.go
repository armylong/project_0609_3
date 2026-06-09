package group

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	g := &PollGroup{UserID: userID, Name: req.Name, Description: req.Description, Cover: req.Cover, IsPublic: req.IsPublic}
	if g.IsPublic == 0 {
		g.IsPublic = 1
	}
	id, err := h.store.Create(g)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	result, _ := h.store.GetByID(id)
	response.Created(c, result)
}

func (h *Handler) GetByID(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	g, err := h.store.GetByID(id)
	if err != nil || g == nil {
		response.NotFound(c, "分组不存在")
		return
	}
	response.Success(c, g)
}

func (h *Handler) List(c *gin.Context) {
	keyword := c.Query("keyword")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	groups, total, err := h.store.List(keyword, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, groups, total, page, pageSize)
}

func (h *Handler) Join(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)
	if err := h.store.JoinGroup(id, userID); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) Leave(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)
	if err := h.store.LeaveGroup(id, userID); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) AddPoll(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	var req struct {
		PollID int64 `json:"poll_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.store.AddPoll(id, req.PollID); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) RemovePoll(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	pollID := server.GetIntParam(c, "poll_id")
	h.store.RemovePoll(id, pollID)
	response.Success(c, nil)
}

func (h *Handler) GetGroupPolls(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	pollIDs, total, err := h.store.GetGroupPolls(id, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, pollIDs, total, page, pageSize)
}

func (h *Handler) MyGroups(c *gin.Context) {
	userID := server.GetUserID(c)
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	groups, total, err := h.store.GetMyGroups(userID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, groups, total, page, pageSize)
}

func (h *Handler) Delete(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	h.store.Delete(id)
	response.Success(c, nil)
}
