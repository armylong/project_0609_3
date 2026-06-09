package report

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type Report struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	TargetType  string    `json:"target_type"`
	TargetID    int64     `json:"target_id"`
	Reason      string    `json:"reason"`
	Description string    `json:"description"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateReportRequest struct {
	TargetType  string `json:"target_type" validate:"required"`
	TargetID    int64  `json:"target_id" validate:"required"`
	Reason      string `json:"reason" validate:"required"`
	Description string `json:"description"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(report *Report) error {
	_, err := s.db.Exec(`INSERT INTO reports (user_id, target_type, target_id, reason, description, status) VALUES (?, ?, ?, ?, ?, 0)`,
		report.UserID, report.TargetType, report.TargetID, report.Reason, report.Description)
	return err
}

func (s *Store) List(status int, page, pageSize int) ([]*Report, int64, error) {
	var total int64
	query := `SELECT COUNT(*) FROM reports WHERE 1=1`
	args := []interface{}{}
	if status >= 0 {
		query += ` AND status=?`
		args = append(args, status)
	}
	s.db.QueryRow(query, args...).Scan(&total)

	query = `SELECT id, user_id, target_type, target_id, reason, description, status, created_at, updated_at FROM reports WHERE 1=1`
	if status >= 0 {
		query += ` AND status=?`
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	reports := []*Report{}
	for rows.Next() {
		r := &Report{}
		err := rows.Scan(&r.ID, &r.UserID, &r.TargetType, &r.TargetID, &r.Reason, &r.Description, &r.Status, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		reports = append(reports, r)
	}
	return reports, total, nil
}

func (s *Store) Process(id int64, status int) error {
	_, err := s.db.Exec(`UPDATE reports SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, status, id)
	return err
}

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	report := &Report{
		UserID:      userID,
		TargetType:  req.TargetType,
		TargetID:    req.TargetID,
		Reason:      req.Reason,
		Description: req.Description,
	}
	if err := h.store.Create(report); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(c, nil)
}

func (h *Handler) List(c *gin.Context) {
	status := server.GetQueryInt(c, "status", -1)
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	reports, total, err := h.store.List(status, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, reports, total, page, pageSize)
}

func (h *Handler) Process(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	status := server.GetQueryInt(c, "status", 1)
	if err := h.store.Process(id, status); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	auth := api.Group("").Use(server.AuthMiddleware(cfg))
	{
		auth.POST("/reports", handler.Create)
	}

	admin := api.Group("/admin/reports").Use(server.AuthMiddleware(cfg), server.AdminOnly())
	{
		admin.GET("", handler.List)
		admin.PUT("/:id/process", handler.Process)
	}
}
