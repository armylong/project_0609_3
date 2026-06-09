package blacklist

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type BlacklistEntry struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	TargetID  int64     `json:"target_id"`
	Reason    string    `json:"reason"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

type AddBlacklistRequest struct {
	TargetID int64  `json:"target_id" validate:"required"`
	Reason   string `json:"reason"`
	Type     string `json:"type"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Add(entry *BlacklistEntry) error {
	_, err := s.db.Exec(`INSERT INTO blacklist (user_id, target_id, reason, type) VALUES (?, ?, ?, ?)`,
		entry.UserID, entry.TargetID, entry.Reason, entry.Type)
	return err
}

func (s *Store) Remove(userID, targetID int64) error {
	_, err := s.db.Exec(`DELETE FROM blacklist WHERE user_id=? AND target_id=?`, userID, targetID)
	return err
}

func (s *Store) IsBlocked(userID, targetID int64) (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM blacklist WHERE user_id=? AND target_id=?`, userID, targetID).Scan(&count)
	return count > 0, err
}

func (s *Store) ListByUser(userID int64, page, pageSize int) ([]*BlacklistEntry, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM blacklist WHERE user_id=?`, userID).Scan(&total)

	rows, err := s.db.Query(`SELECT id, user_id, target_id, reason, type, created_at FROM blacklist WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	entries := []*BlacklistEntry{}
	for rows.Next() {
		e := &BlacklistEntry{}
		rows.Scan(&e.ID, &e.UserID, &e.TargetID, &e.Reason, &e.Type, &e.CreatedAt)
		entries = append(entries, e)
	}
	return entries, total, nil
}

func (s *Store) ListBlockedByUser(userID int64) ([]int64, error) {
	rows, err := s.db.Query(`SELECT target_id FROM blacklist WHERE user_id=?`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []int64{}
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		ids = append(ids, id)
	}
	return ids, nil
}

type Service struct {
	store *Store
	cfg   *config.Config
}

func NewService(store *Store, cfg *config.Config) *Service {
	return &Service{store: store, cfg: cfg}
}

func (svc *Service) Add(userID int64, req *AddBlacklistRequest) error {
	if req.TargetID == 0 {
		return errors.New("目标用户ID不能为空")
	}
	if req.TargetID == userID {
		return errors.New("不能拉黑自己")
	}
	blocked, _ := svc.store.IsBlocked(userID, req.TargetID)
	if blocked {
		return errors.New("已经拉黑了")
	}
	entry := &BlacklistEntry{
		UserID:   userID,
		TargetID: req.TargetID,
		Reason:   req.Reason,
		Type:     req.Type,
	}
	if entry.Type == "" {
		entry.Type = "user"
	}
	return svc.store.Add(entry)
}

func (svc *Service) Remove(userID, targetID int64) error {
	return svc.store.Remove(userID, targetID)
}

func (svc *Service) IsBlocked(userID, targetID int64) (bool, error) {
	return svc.store.IsBlocked(userID, targetID)
}

func (svc *Service) List(userID int64, page, pageSize int) ([]*BlacklistEntry, int64, error) {
	return svc.store.ListByUser(userID, page, pageSize)
}

func (svc *Service) ListBlockedIDs(userID int64) ([]int64, error) {
	return svc.store.ListBlockedByUser(userID)
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Add(c *gin.Context) {
	var req AddBlacklistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	if err := h.svc.Add(userID, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) Remove(c *gin.Context) {
	targetID := server.GetIntParam(c, "user_id")
	userID := server.GetUserID(c)
	if err := h.svc.Remove(userID, targetID); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) Check(c *gin.Context) {
	targetID := server.GetIntParam(c, "user_id")
	userID := server.GetUserID(c)
	blocked, _ := h.svc.IsBlocked(userID, targetID)
	response.Success(c, gin.H{"blocked": blocked})
}

func (h *Handler) List(c *gin.Context) {
	userID := server.GetUserID(c)
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	entries, total, err := h.svc.List(userID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, entries, total, page, pageSize)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	svc := NewService(store, cfg)
	handler := NewHandler(svc)

	auth := api.Group("/blacklist").Use(server.AuthMiddleware(cfg))
	{
		auth.POST("", handler.Add)
		auth.DELETE("/:user_id", handler.Remove)
		auth.GET("/:user_id/check", handler.Check)
		auth.GET("", handler.List)
	}
}
