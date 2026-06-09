package follow

import (
	"database/sql"
	"errors"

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

func (s *Store) Follow(followerID, followingID int64) error {
	if followerID == followingID {
		return errors.New("不能关注自己")
	}
	var count int
	s.db.QueryRow(`SELECT COUNT(*) FROM follows WHERE follower_id=? AND following_id=?`, followerID, followingID).Scan(&count)
	if count > 0 {
		return errors.New("已经关注了")
	}
	s.db.Exec(`INSERT INTO follows (follower_id, following_id) VALUES (?, ?)`, followerID, followingID)
	s.db.Exec(`UPDATE user_profiles SET following_count=following_count+1 WHERE user_id=?`, followerID)
	s.db.Exec(`UPDATE user_profiles SET follower_count=follower_count+1 WHERE user_id=?`, followingID)
	return nil
}

func (s *Store) Unfollow(followerID, followingID int64) error {
	result, _ := s.db.Exec(`DELETE FROM follows WHERE follower_id=? AND following_id=?`, followerID, followingID)
	if affected, _ := result.RowsAffected(); affected > 0 {
		s.db.Exec(`UPDATE user_profiles SET following_count=following_count-1 WHERE user_id=? AND following_count>0`, followerID)
		s.db.Exec(`UPDATE user_profiles SET follower_count=follower_count-1 WHERE user_id=? AND follower_count>0`, followingID)
	}
	return nil
}

func (s *Store) IsFollowing(followerID, followingID int64) bool {
	var count int
	s.db.QueryRow(`SELECT COUNT(*) FROM follows WHERE follower_id=? AND following_id=?`, followerID, followingID).Scan(&count)
	return count > 0
}

func (s *Store) GetFollowers(userID int64, page, pageSize int) ([]int64, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM follows WHERE following_id=?`, userID).Scan(&total)

	rows, err := s.db.Query(`SELECT follower_id FROM follows WHERE following_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	ids := []int64{}
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		ids = append(ids, id)
	}
	return ids, total, nil
}

func (s *Store) GetFollowing(userID int64, page, pageSize int) ([]int64, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM follows WHERE follower_id=?`, userID).Scan(&total)

	rows, err := s.db.Query(`SELECT following_id FROM follows WHERE follower_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	ids := []int64{}
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		ids = append(ids, id)
	}
	return ids, total, nil
}

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) Follow(c *gin.Context) {
	userID := server.GetIntParam(c, "user_id")
	followerID := server.GetUserID(c)
	if err := h.store.Follow(followerID, userID); err != nil {
		response.Error(c, 400, 400, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) Unfollow(c *gin.Context) {
	userID := server.GetIntParam(c, "user_id")
	followerID := server.GetUserID(c)
	h.store.Unfollow(followerID, userID)
	response.Success(c, nil)
}

func (h *Handler) IsFollowing(c *gin.Context) {
	userID := server.GetIntParam(c, "user_id")
	followerID := server.GetUserID(c)
	following := h.store.IsFollowing(followerID, userID)
	response.Success(c, gin.H{"following": following})
}

func (h *Handler) GetFollowers(c *gin.Context) {
	userID := server.GetIntParam(c, "user_id")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	ids, total, err := h.store.GetFollowers(userID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, ids, total, page, pageSize)
}

func (h *Handler) GetFollowing(c *gin.Context) {
	userID := server.GetIntParam(c, "user_id")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	ids, total, err := h.store.GetFollowing(userID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, ids, total, page, pageSize)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	auth := api.Group("").Use(server.AuthMiddleware(cfg))
	{
		auth.POST("/users/:user_id/follow", handler.Follow)
		auth.DELETE("/users/:user_id/follow", handler.Unfollow)
		auth.GET("/users/:user_id/following/check", handler.IsFollowing)
	}

	api.GET("/users/:user_id/followers", handler.GetFollowers)
	api.GET("/users/:user_id/following", handler.GetFollowing)
}
