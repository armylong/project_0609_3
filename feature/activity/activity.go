package activity

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type UserActivity struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Action    string    `json:"action"`
	TargetID  int64     `json:"target_id"`
	Detail    string    `json:"detail"`
	IPAddress string    `json:"ip_address"`
	CreatedAt time.Time `json:"created_at"`
}

type ActivitySummary struct {
	TotalPolls    int64 `json:"total_polls"`
	TotalVotes    int64 `json:"total_votes"`
	TotalComments int64 `json:"total_comments"`
	TotalFavorites int64 `json:"total_favorites"`
	TotalFollows  int64 `json:"total_follows"`
	TotalGroups   int64 `json:"total_groups"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Log(activity *UserActivity) error {
	_, err := s.db.Exec(`INSERT INTO user_activities (user_id, action, target_id, detail, ip_address) VALUES (?, ?, ?, ?, ?)`,
		activity.UserID, activity.Action, activity.TargetID, activity.Detail, activity.IPAddress)
	return err
}

func (s *Store) GetByUser(userID int64, action string, page, pageSize int) ([]*UserActivity, int64, error) {
	var total int64
	query := `SELECT COUNT(*) FROM user_activities WHERE user_id=?`
	args := []interface{}{userID}
	if action != "" {
		query += ` AND action=?`
		args = append(args, action)
	}
	s.db.QueryRow(query, args...).Scan(&total)

	query = `SELECT id, user_id, action, target_id, detail, ip_address, created_at FROM user_activities WHERE user_id=?`
	args2 := []interface{}{userID}
	if action != "" {
		query += ` AND action=?`
		args2 = append(args2, action)
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args2 = append(args2, pageSize, (page-1)*pageSize)

	rows, err := s.db.Query(query, args2...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	activities := []*UserActivity{}
	for rows.Next() {
		a := &UserActivity{}
		rows.Scan(&a.ID, &a.UserID, &a.Action, &a.TargetID, &a.Detail, &a.IPAddress, &a.CreatedAt)
		activities = append(activities, a)
	}
	return activities, total, nil
}

func (s *Store) GetSummary(userID int64) (*ActivitySummary, error) {
	summary := &ActivitySummary{}
	s.db.QueryRow(`SELECT COUNT(*) FROM polls WHERE user_id=?`, userID).Scan(&summary.TotalPolls)
	s.db.QueryRow(`SELECT COUNT(*) FROM votes WHERE user_id=?`, userID).Scan(&summary.TotalVotes)
	s.db.QueryRow(`SELECT COUNT(*) FROM comments WHERE user_id=? AND status=1`, userID).Scan(&summary.TotalComments)
	s.db.QueryRow(`SELECT COUNT(*) FROM poll_favorites WHERE user_id=?`, userID).Scan(&summary.TotalFavorites)
	s.db.QueryRow(`SELECT COUNT(*) FROM follows WHERE follower_id=?`, userID).Scan(&summary.TotalFollows)
	s.db.QueryRow(`SELECT COUNT(*) FROM group_members WHERE user_id=?`, userID).Scan(&summary.TotalGroups)
	return summary, nil
}

func (s *Store) GetRecentActivities(userID int64, limit int) ([]*UserActivity, error) {
	rows, err := s.db.Query(`SELECT id, user_id, action, target_id, detail, ip_address, created_at FROM user_activities WHERE user_id=? ORDER BY created_at DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	activities := []*UserActivity{}
	for rows.Next() {
		a := &UserActivity{}
		rows.Scan(&a.ID, &a.UserID, &a.Action, &a.TargetID, &a.Detail, &a.IPAddress, &a.CreatedAt)
		activities = append(activities, a)
	}
	return activities, nil
}

func (s *Store) GetActivityTrend(userID int64, days int) ([]map[string]interface{}, error) {
	rows, err := s.db.Query(`SELECT DATE(created_at) as date, COUNT(*) as count FROM user_activities WHERE user_id=? AND created_at >= date('now', '-'||?||' days') GROUP BY DATE(created_at) ORDER BY date`, userID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []map[string]interface{}{}
	for rows.Next() {
		var date string
		var count int
		rows.Scan(&date, &count)
		result = append(result, map[string]interface{}{"date": date, "count": count})
	}
	return result, nil
}

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) GetActivities(c *gin.Context) {
	userID := server.GetUserID(c)
	action := c.Query("action")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	activities, total, err := h.store.GetByUser(userID, action, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, activities, total, page, pageSize)
}

func (h *Handler) GetSummary(c *gin.Context) {
	userID := server.GetUserID(c)
	summary, err := h.store.GetSummary(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, summary)
}

func (h *Handler) GetRecent(c *gin.Context) {
	userID := server.GetUserID(c)
	limit := server.GetQueryInt(c, "limit", 20)
	activities, err := h.store.GetRecentActivities(userID, limit)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, activities)
}

func (h *Handler) GetTrend(c *gin.Context) {
	userID := server.GetUserID(c)
	days := server.GetQueryInt(c, "days", 30)
	trend, err := h.store.GetActivityTrend(userID, days)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, trend)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	auth := api.Group("/activities").Use(server.AuthMiddleware(cfg))
	{
		auth.GET("", handler.GetActivities)
		auth.GET("/summary", handler.GetSummary)
		auth.GET("/recent", handler.GetRecent)
		auth.GET("/trend", handler.GetTrend)
	}
}
