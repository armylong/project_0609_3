package stat

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type PollStat struct {
	ID            int64     `json:"id"`
	PollID        int64     `json:"id"`
	StatDate      string    `json:"stat_date"`
	ViewCount     int       `json:"view_count"`
	VoteCount     int       `json:"vote_count"`
	CommentCount  int       `json:"comment_count"`
}

type DashboardStats struct {
	TotalPolls      int64 `json:"total_polls"`
	TotalVotes      int64 `json:"total_votes"`
	TotalComments   int64 `json:"total_comments"`
	TotalUsers      int64 `json:"total_users"`
	TodayPolls      int64 `json:"today_polls"`
	TodayVotes      int64 `json:"today_votes"`
	ActivePolls     int64 `json:"active_polls"`
	PendingReports  int64 `json:"pending_reports"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) GetDashboard() (*DashboardStats, error) {
	stats := &DashboardStats{}
	s.db.QueryRow(`SELECT COUNT(*) FROM polls`).Scan(&stats.TotalPolls)
	s.db.QueryRow(`SELECT COUNT(*) FROM votes`).Scan(&stats.TotalVotes)
	s.db.QueryRow(`SELECT COUNT(*) FROM comments WHERE status=1`).Scan(&stats.TotalComments)
	s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE status=1`).Scan(&stats.TotalUsers)
	s.db.QueryRow(`SELECT COUNT(*) FROM polls WHERE status=1`).Scan(&stats.ActivePolls)
	s.db.QueryRow(`SELECT COUNT(*) FROM reports WHERE status=0`).Scan(&stats.PendingReports)

	today := time.Now().Format("2006-01-02")
	s.db.QueryRow(`SELECT COUNT(*) FROM polls WHERE DATE(created_at)=?`, today).Scan(&stats.TodayPolls)
	s.db.QueryRow(`SELECT COUNT(*) FROM votes WHERE DATE(created_at)=?`, today).Scan(&stats.TodayVotes)

	return stats, nil
}

func (s *Store) GetPollStats(pollID int64, days int) ([]*PollStat, error) {
	rows, err := s.db.Query(`SELECT id, poll_id, stat_date, view_count, vote_count, comment_count FROM poll_stats WHERE poll_id=? ORDER BY stat_date DESC LIMIT ?`, pollID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := []*PollStat{}
	for rows.Next() {
		s := &PollStat{}
		err := rows.Scan(&s.ID, &s.PollID, &s.StatDate, &s.ViewCount, &s.VoteCount, &s.CommentCount)
		if err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}

func (s *Store) GetTrendingPolls(limit int) ([]map[string]interface{}, error) {
	rows, err := s.db.Query(`SELECT id, title, vote_count, view_count FROM polls WHERE status=1 ORDER BY vote_count DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []map[string]interface{}{}
	for rows.Next() {
		var id int64
		var title string
		var voteCount, viewCount int
		rows.Scan(&id, &title, &voteCount, &viewCount)
		result = append(result, map[string]interface{}{
			"id": id, "title": title, "vote_count": voteCount, "view_count": viewCount,
		})
	}
	return result, nil
}

func (s *Store) GetVoteTrend(days int) ([]map[string]interface{}, error) {
	rows, err := s.db.Query(`SELECT DATE(created_at) as date, COUNT(*) as count FROM votes GROUP BY DATE(created_at) ORDER BY date DESC LIMIT ?`, days)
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

func (h *Handler) Dashboard(c *gin.Context) {
	stats, err := h.store.GetDashboard()
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, stats)
}

func (h *Handler) PollStats(c *gin.Context) {
	pollID := server.GetIntParam(c, "id")
	days := server.GetQueryInt(c, "days", 30)
	stats, err := h.store.GetPollStats(pollID, days)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, stats)
}

func (h *Handler) Trending(c *gin.Context) {
	limit := server.GetQueryInt(c, "limit", 10)
	polls, err := h.store.GetTrendingPolls(limit)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, polls)
}

func (h *Handler) VoteTrend(c *gin.Context) {
	days := server.GetQueryInt(c, "days", 30)
	trend, err := h.store.GetVoteTrend(days)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, trend)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	api.GET("/stats/dashboard", handler.Dashboard)
	api.GET("/stats/trending", handler.Trending)
	api.GET("/stats/vote-trend", handler.VoteTrend)
	api.GET("/polls/:id/stats", handler.PollStats)
}
