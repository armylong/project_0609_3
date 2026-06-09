package export

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type ExportRecord struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	PollID    int64     `json:"id"`
	Format    string    `json:"format"`
	Status    int       `json:"status"`
	FilePath  string    `json:"file_path"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) GetPollResults(pollID int64) ([]map[string]interface{}, error) {
	rows, err := s.db.Query(`SELECT o.id, o.content, o.vote_count, p.title, p.description, p.is_anonymous FROM poll_options o JOIN polls p ON o.poll_id=p.id WHERE o.poll_id=? ORDER BY o.sort_order`, pollID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []map[string]interface{}{}
	for rows.Next() {
		var id, voteCount int64
		var content, title, description string
		var isAnonymous int
		rows.Scan(&id, &content, &voteCount, &title, &description, &isAnonymous)
		results = append(results, map[string]interface{}{
			"option_id": id, "content": content, "vote_count": voteCount,
			"poll_title": title, "poll_description": description, "is_anonymous": isAnonymous,
		})
	}
	return results, nil
}

func (s *Store) GetPollVoters(pollID int64) ([]map[string]interface{}, error) {
	rows, err := s.db.Query(`SELECT v.id, v.option_id, v.user_id, v.ip_address, v.created_at, o.content as option_content FROM votes v JOIN poll_options o ON v.option_id=o.id WHERE v.poll_id=? ORDER BY v.created_at`, pollID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	voters := []map[string]interface{}{}
	for rows.Next() {
		var id, optionID, userID int64
		var ipAddress, optionContent string
		var createdAt time.Time
		rows.Scan(&id, &optionID, &userID, &ipAddress, &createdAt, &optionContent)
		voters = append(voters, map[string]interface{}{
			"vote_id": id, "option_id": optionID, "user_id": userID,
			"ip_address": ipAddress, "created_at": createdAt, "option_content": optionContent,
		})
	}
	return voters, nil
}

func (s *Store) GetPollComments(pollID int64) ([]map[string]interface{}, error) {
	rows, err := s.db.Query(`SELECT c.id, c.user_id, c.content, c.like_count, c.created_at, u.nickname FROM comments c LEFT JOIN users u ON c.user_id=u.id WHERE c.poll_id=? AND c.status=1 ORDER BY c.created_at`, pollID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := []map[string]interface{}{}
	for rows.Next() {
		var id, userID int64
		var content, nickname string
		var likeCount int
		var createdAt time.Time
		rows.Scan(&id, &userID, &content, &likeCount, &createdAt, &nickname)
		comments = append(comments, map[string]interface{}{
			"comment_id": id, "user_id": userID, "content": content,
			"like_count": likeCount, "created_at": createdAt, "nickname": nickname,
		})
	}
	return comments, nil
}

func (s *Store) CreateRecord(record *ExportRecord) error {
	_, err := s.db.Exec(`INSERT INTO export_records (user_id, poll_id, format, status) VALUES (?, ?, ?, ?)`,
		record.UserID, record.PollID, record.Format, record.Status)
	return err
}

func (s *Store) GetExportHistory(userID int64, page, pageSize int) ([]*ExportRecord, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM export_records WHERE user_id=?`, userID).Scan(&total)

	rows, err := s.db.Query(`SELECT id, user_id, poll_id, format, status, created_at FROM export_records WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	records := []*ExportRecord{}
	for rows.Next() {
		r := &ExportRecord{}
		rows.Scan(&r.ID, &r.UserID, &r.PollID, &r.Format, &r.Status, &r.CreatedAt)
		records = append(records, r)
	}
	return records, total, nil
}

type Handler struct {
	store *Store
	cfg   *config.Config
}

func NewHandler(store *Store, cfg *config.Config) *Handler {
	return &Handler{store: store, cfg: cfg}
}

func (h *Handler) ExportCSV(c *gin.Context) {
	pollID := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)

	results, err := h.store.GetPollResults(pollID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	h.store.CreateRecord(&ExportRecord{UserID: userID, PollID: pollID, Format: "csv", Status: 1})

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=poll_%d_results.csv", pollID))

	writer := csv.NewWriter(c.Writer)
	writer.Write([]string{"选项ID", "选项内容", "票数", "投票标题", "投票描述", "是否匿名"})
	for _, r := range results {
		writer.Write([]string{
			fmt.Sprintf("%v", r["option_id"]),
			fmt.Sprintf("%v", r["content"]),
			fmt.Sprintf("%v", r["vote_count"]),
			fmt.Sprintf("%v", r["poll_title"]),
			fmt.Sprintf("%v", r["poll_description"]),
			fmt.Sprintf("%v", r["is_anonymous"]),
		})
	}
	writer.Flush()
}

func (h *Handler) ExportJSON(c *gin.Context) {
	pollID := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)

	results, _ := h.store.GetPollResults(pollID)
	voters, _ := h.store.GetPollVoters(pollID)
	comments, _ := h.store.GetPollComments(pollID)

	h.store.CreateRecord(&ExportRecord{UserID: userID, PollID: pollID, Format: "json", Status: 1})

	data := map[string]interface{}{
		"results":  results,
		"voters":   voters,
		"comments": comments,
	}

	c.Header("Content-Type", "application/json; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=poll_%d_results.json", pollID))
	json.NewEncoder(c.Writer).Encode(data)
}

func (h *Handler) ExportVotersCSV(c *gin.Context) {
	pollID := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)

	voters, err := h.store.GetPollVoters(pollID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	h.store.CreateRecord(&ExportRecord{UserID: userID, PollID: pollID, Format: "csv_voters", Status: 1})

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=poll_%d_voters.csv", pollID))

	writer := csv.NewWriter(c.Writer)
	writer.Write([]string{"投票ID", "选项ID", "用户ID", "IP地址", "投票时间", "选项内容"})
	for _, v := range voters {
		writer.Write([]string{
			fmt.Sprintf("%v", v["vote_id"]),
			fmt.Sprintf("%v", v["option_id"]),
			fmt.Sprintf("%v", v["user_id"]),
			fmt.Sprintf("%v", v["ip_address"]),
			fmt.Sprintf("%v", v["created_at"]),
			fmt.Sprintf("%v", v["option_content"]),
		})
	}
	writer.Flush()
}

func (h *Handler) ExportHistory(c *gin.Context) {
	userID := server.GetUserID(c)
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	records, total, err := h.store.GetExportHistory(userID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, records, total, page, pageSize)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store, cfg)

	auth := api.Group("").Use(server.AuthMiddleware(cfg))
	{
		auth.GET("/polls/:id/export/csv", handler.ExportCSV)
		auth.GET("/polls/:id/export/json", handler.ExportJSON)
		auth.GET("/polls/:id/export/voters", handler.ExportVotersCSV)
		auth.GET("/export/history", handler.ExportHistory)
	}
}
