package notification

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type Notification struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Type      string    `json:"type"`
	IsRead    int       `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(n *Notification) error {
	_, err := s.db.Exec(`INSERT INTO notifications (user_id, title, content, type) VALUES (?, ?, ?, ?)`,
		n.UserID, n.Title, n.Content, n.Type)
	return err
}

func (s *Store) ListByUser(userID int64, page, pageSize int) ([]*Notification, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id=?`, userID).Scan(&total)

	rows, err := s.db.Query(`SELECT id, user_id, title, content, type, is_read, created_at FROM notifications WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	notifications := []*Notification{}
	for rows.Next() {
		n := &Notification{}
		err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.Type, &n.IsRead, &n.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		notifications = append(notifications, n)
	}
	return notifications, total, nil
}

func (s *Store) MarkRead(id, userID int64) error {
	_, err := s.db.Exec(`UPDATE notifications SET is_read=1 WHERE id=? AND user_id=?`, id, userID)
	return err
}

func (s *Store) MarkAllRead(userID int64) error {
	_, err := s.db.Exec(`UPDATE notifications SET is_read=1 WHERE user_id=? AND is_read=0`, userID)
	return err
}

func (s *Store) CountUnread(userID int64) (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id=? AND is_read=0`, userID).Scan(&count)
	return count, err
}

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) List(c *gin.Context) {
	userID := server.GetUserID(c)
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	notifications, total, err := h.store.ListByUser(userID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, notifications, total, page, pageSize)
}

func (h *Handler) MarkRead(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)
	if err := h.store.MarkRead(id, userID); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	userID := server.GetUserID(c)
	if err := h.store.MarkAllRead(userID); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) CountUnread(c *gin.Context) {
	userID := server.GetUserID(c)
	count, err := h.store.CountUnread(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, gin.H{"count": count})
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	auth := api.Group("/notifications").Use(server.AuthMiddleware(cfg))
	{
		auth.GET("", handler.List)
		auth.PUT("/:id/read", handler.MarkRead)
		auth.PUT("/read-all", handler.MarkAllRead)
		auth.GET("/unread-count", handler.CountUnread)
	}
}
