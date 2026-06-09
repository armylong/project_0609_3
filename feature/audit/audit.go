package audit

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type AuditLog struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	Action     string    `json:"action"`
	TargetType string    `json:"target_type"`
	TargetID   int64     `json:"target_id"`
	Detail     string    `json:"detail"`
	IPAddress  string    `json:"ip_address"`
	CreatedAt  time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(log *AuditLog) error {
	_, err := s.db.Exec(`INSERT INTO audit_logs (user_id, action, target_type, target_id, detail, ip_address) VALUES (?, ?, ?, ?, ?, ?)`,
		log.UserID, log.Action, log.TargetType, log.TargetID, log.Detail, log.IPAddress)
	return err
}

func (s *Store) List(userID int64, action string, page, pageSize int) ([]*AuditLog, int64, error) {
	var total int64
	query := `SELECT COUNT(*) FROM audit_logs WHERE 1=1`
	args := []interface{}{}
	if userID > 0 {
		query += ` AND user_id=?`
		args = append(args, userID)
	}
	if action != "" {
		query += ` AND action=?`
		args = append(args, action)
	}
	s.db.QueryRow(query, args...).Scan(&total)

	query = `SELECT id, user_id, action, target_type, target_id, detail, ip_address, created_at FROM audit_logs WHERE 1=1`
	if userID > 0 {
		query += ` AND user_id=?`
	}
	if action != "" {
		query += ` AND action=?`
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	logs := []*AuditLog{}
	for rows.Next() {
		l := &AuditLog{}
		err := rows.Scan(&l.ID, &l.UserID, &l.Action, &l.TargetType, &l.TargetID, &l.Detail, &l.IPAddress, &l.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, l)
	}
	return logs, total, nil
}

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) List(c *gin.Context) {
	userID := server.GetQueryInt(c, "user_id", 0)
	action := c.Query("action")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	logs, total, err := h.store.List(int64(userID), action, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, logs, total, page, pageSize)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	admin := api.Group("/admin/audit-logs").Use(server.AuthMiddleware(cfg), server.AdminOnly())
	{
		admin.GET("", handler.List)
	}
}
