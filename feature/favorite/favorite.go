package favorite

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type Favorite struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	PollID    int64     `json:"poll_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Add(userID, pollID int64) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO poll_favorites (user_id, poll_id) VALUES (?, ?)`, userID, pollID)
	return err
}

func (s *Store) Remove(userID, pollID int64) error {
	_, err := s.db.Exec(`DELETE FROM poll_favorites WHERE user_id=? AND poll_id=?`, userID, pollID)
	return err
}

func (s *Store) Check(userID, pollID int64) (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM poll_favorites WHERE user_id=? AND poll_id=?`, userID, pollID).Scan(&count)
	return count > 0, err
}

func (s *Store) ListByUser(userID int64, page, pageSize int) ([]int64, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM poll_favorites WHERE user_id=?`, userID).Scan(&total)

	rows, err := s.db.Query(`SELECT poll_id FROM poll_favorites WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	pollIDs := []int64{}
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		pollIDs = append(pollIDs, id)
	}
	return pollIDs, total, nil
}

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) Add(c *gin.Context) {
	pollID := server.GetIntParam(c, "poll_id")
	userID := server.GetUserID(c)
	if err := h.store.Add(userID, pollID); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) Remove(c *gin.Context) {
	pollID := server.GetIntParam(c, "poll_id")
	userID := server.GetUserID(c)
	h.store.Remove(userID, pollID)
	response.Success(c, nil)
}

func (h *Handler) Check(c *gin.Context) {
	pollID := server.GetIntParam(c, "poll_id")
	userID := server.GetUserID(c)
	favorited, _ := h.store.Check(userID, pollID)
	response.Success(c, gin.H{"favorited": favorited})
}

func (h *Handler) List(c *gin.Context) {
	userID := server.GetUserID(c)
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	pollIDs, total, err := h.store.ListByUser(userID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, pollIDs, total, page, pageSize)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	auth := api.Group("/favorites").Use(server.AuthMiddleware(cfg))
	{
		auth.POST("/:poll_id", handler.Add)
		auth.DELETE("/:poll_id", handler.Remove)
		auth.GET("/:poll_id/check", handler.Check)
		auth.GET("", handler.List)
	}
}
