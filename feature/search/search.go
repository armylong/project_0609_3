package search

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) SaveHistory(userID int64, keyword string) error {
	_, err := s.db.Exec(`INSERT INTO search_history (user_id, keyword) VALUES (?, ?)`, userID, keyword)
	return err
}

func (s *Store) GetHistory(userID int64, limit int) ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT keyword FROM search_history WHERE user_id=? ORDER BY created_at DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keywords := []string{}
	for rows.Next() {
		var kw string
		rows.Scan(&kw)
		keywords = append(keywords, kw)
	}
	return keywords, nil
}

func (s *Store) ClearHistory(userID int64) error {
	_, err := s.db.Exec(`DELETE FROM search_history WHERE user_id=?`, userID)
	return err
}

func (s *Store) GetHotKeywords(limit int) ([]map[string]interface{}, error) {
	rows, err := s.db.Query(`SELECT keyword, COUNT(*) as count FROM search_history GROUP BY keyword ORDER BY count DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []map[string]interface{}{}
	for rows.Next() {
		var keyword string
		var count int
		rows.Scan(&keyword, &count)
		result = append(result, map[string]interface{}{"keyword": keyword, "count": count})
	}
	return result, nil
}

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) GetHistory(c *gin.Context) {
	userID := server.GetUserID(c)
	limit := server.GetQueryInt(c, "limit", 20)
	keywords, err := h.store.GetHistory(userID, limit)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, keywords)
}

func (h *Handler) ClearHistory(c *gin.Context) {
	userID := server.GetUserID(c)
	if err := h.store.ClearHistory(userID); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) HotKeywords(c *gin.Context) {
	limit := server.GetQueryInt(c, "limit", 20)
	keywords, err := h.store.GetHotKeywords(limit)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, keywords)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	api.GET("/search/hot", handler.HotKeywords)

	auth := api.Group("/search").Use(server.AuthMiddleware(cfg))
	{
		auth.GET("/history", handler.GetHistory)
		auth.DELETE("/history", handler.ClearHistory)
	}
}
