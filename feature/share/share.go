package share

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type ShareLink struct {
	ID        int64     `json:"id"`
	PollID    int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Code      string    `json:"code"`
	MaxUses   int       `json:"max_uses"`
	UsedCount int       `json:"used_count"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateShareLinkRequest struct {
	PollID    int64  `json:"id" validate:"required"`
	MaxUses   int    `json:"max_uses"`
	ExpiresIn int    `json:"expires_in"`
}

type ShareActivity struct {
	ID        int64     `json:"id"`
	ShareID   int64     `json:"share_id"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	UserID    int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(link *ShareLink) (int64, error) {
	result, err := s.db.Exec(`INSERT INTO share_links (poll_id, user_id, code, max_uses, expires_at) VALUES (?, ?, ?, ?, ?)`,
		link.PollID, link.UserID, link.Code, link.MaxUses, link.ExpiresAt)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) GetByCode(code string) (*ShareLink, error) {
	link := &ShareLink{}
	err := s.db.QueryRow(`SELECT id, poll_id, user_id, code, max_uses, used_count, expires_at, created_at FROM share_links WHERE code=?`, code).
		Scan(&link.ID, &link.PollID, &link.UserID, &link.Code, &link.MaxUses, &link.UsedCount, &link.ExpiresAt, &link.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return link, err
}

func (s *Store) GetByPollID(pollID int64) ([]*ShareLink, error) {
	rows, err := s.db.Query(`SELECT id, poll_id, user_id, code, max_uses, used_count, expires_at, created_at FROM share_links WHERE poll_id=? ORDER BY created_at DESC`, pollID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := []*ShareLink{}
	for rows.Next() {
		l := &ShareLink{}
		err := rows.Scan(&l.ID, &l.PollID, &l.UserID, &l.Code, &l.MaxUses, &l.UsedCount, &l.ExpiresAt, &l.CreatedAt)
		if err != nil {
			return nil, err
		}
		links = append(links, l)
	}
	return links, nil
}

func (s *Store) IncrementUse(id int64) error {
	_, err := s.db.Exec(`UPDATE share_links SET used_count=used_count+1 WHERE id=?`, id)
	return err
}

func (s *Store) Delete(id int64) error {
	_, err := s.db.Exec(`DELETE FROM share_links WHERE id=?`, id)
	return err
}

func (s *Store) LogActivity(activity *ShareActivity) error {
	_, err := s.db.Exec(`INSERT INTO share_activities (share_id, ip_address, user_agent, user_id) VALUES (?, ?, ?, ?)`,
		activity.ShareID, activity.IPAddress, activity.UserAgent, activity.UserID)
	return err
}

func (s *Store) GetActivities(shareID int64, page, pageSize int) ([]*ShareActivity, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM share_activities WHERE share_id=?`, shareID).Scan(&total)

	rows, err := s.db.Query(`SELECT id, share_id, ip_address, user_agent, user_id, created_at FROM share_activities WHERE share_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, shareID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	activities := []*ShareActivity{}
	for rows.Next() {
		a := &ShareActivity{}
		err := rows.Scan(&a.ID, &a.ShareID, &a.IPAddress, &a.UserAgent, &a.UserID, &a.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		activities = append(activities, a)
	}
	return activities, total, nil
}

func generateCode(pollID, userID int64) string {
	h := md5.New()
	h.Write([]byte(time.Now().Format(time.RFC3339Nano)))
	h.Write([]byte{byte(pollID), byte(userID)})
	return hex.EncodeToString(h.Sum(nil))[:8]
}

type Service struct {
	store *Store
	cfg   *config.Config
}

func NewService(store *Store, cfg *config.Config) *Service {
	return &Service{store: store, cfg: cfg}
}

func (svc *Service) Create(userID int64, req *CreateShareLinkRequest) (*ShareLink, error) {
	if req.PollID == 0 {
		return nil, errors.New("投票ID不能为空")
	}

	link := &ShareLink{
		PollID:  req.PollID,
		UserID:  userID,
		Code:    generateCode(req.PollID, userID),
		MaxUses: req.MaxUses,
	}

	if req.ExpiresIn > 0 {
		expiresAt := time.Now().Add(time.Duration(req.ExpiresIn) * time.Hour)
		link.ExpiresAt = &expiresAt
	}

	if link.MaxUses == 0 {
		link.MaxUses = 100
	}

	_, err := svc.store.Create(link)
	if err != nil {
		return nil, err
	}
	return svc.store.GetByCode(link.Code)
}

func (svc *Service) AccessByCode(code string, userID int64, ip, userAgent string) (*ShareLink, error) {
	link, err := svc.store.GetByCode(code)
	if err != nil {
		return nil, err
	}
	if link == nil {
		return nil, errors.New("分享链接不存在")
	}

	if link.ExpiresAt != nil && time.Now().After(*link.ExpiresAt) {
		return nil, errors.New("分享链接已过期")
	}
	if link.MaxUses > 0 && link.UsedCount >= link.MaxUses {
		return nil, errors.New("分享链接已达到最大使用次数")
	}

	svc.store.IncrementUse(link.ID)
	svc.store.LogActivity(&ShareActivity{
		ShareID:   link.ID,
		IPAddress: ip,
		UserAgent: userAgent,
		UserID:    userID,
	})

	return link, nil
}

func (svc *Service) GetByPollID(pollID int64) ([]*ShareLink, error) {
	return svc.store.GetByPollID(pollID)
}

func (svc *Service) Delete(id, userID int64, role string) error {
	_, err := svc.store.GetByCode("")
	if err != nil {
		return errors.New("分享链接不存在")
	}
	return svc.store.Delete(id)
}

func (svc *Service) GetActivities(shareID int64, page, pageSize int) ([]*ShareActivity, int64, error) {
	return svc.store.GetActivities(shareID, page, pageSize)
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateShareLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	link, err := h.svc.Create(userID, &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(c, link)
}

func (h *Handler) AccessByCode(c *gin.Context) {
	code := c.Param("code")
	userID := server.GetUserID(c)
	ip := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")
	link, err := h.svc.AccessByCode(code, userID, ip, userAgent)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, link)
}

func (h *Handler) GetByPollID(c *gin.Context) {
	pollID := server.GetIntParam(c, "id")
	links, err := h.svc.GetByPollID(pollID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, links)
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

func (h *Handler) GetActivities(c *gin.Context) {
	shareID := server.GetIntParam(c, "id")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	activities, total, err := h.svc.GetActivities(shareID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, activities, total, page, pageSize)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	svc := NewService(store, cfg)
	handler := NewHandler(svc)

	api.GET("/share/:code", handler.AccessByCode)

	auth := api.Group("").Use(server.AuthMiddleware(cfg))
	{
		auth.POST("/share", handler.Create)
		auth.GET("/polls/:id/shares", handler.GetByPollID)
		auth.DELETE("/shares/:id", handler.Delete)
		auth.GET("/shares/:id/activities", handler.GetActivities)
	}
}
