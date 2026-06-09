package profile

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type UserProfile struct {
	ID             int64  `json:"id"`
	UserID         int64  `json:"user_id"`
	Bio            string `json:"bio"`
	Location       string `json:"location"`
	Website        string `json:"website"`
	Birthday       string `json:"birthday"`
	Gender         int    `json:"gender"`
	PollCount      int    `json:"poll_count"`
	VoteCount      int    `json:"vote_count"`
	CommentCount   int    `json:"comment_count"`
	FollowerCount  int    `json:"follower_count"`
	FollowingCount int    `json:"following_count"`
}

type UpdateProfileRequest struct {
	Bio      string `json:"bio"`
	Location string `json:"location"`
	Website  string `json:"website"`
	Birthday string `json:"birthday"`
	Gender   int    `json:"gender"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) GetByUserID(userID int64) (*UserProfile, error) {
	p := &UserProfile{}
	err := s.db.QueryRow(`SELECT id, user_id, bio, location, website, birthday, gender, poll_count, vote_count, comment_count, follower_count, following_count FROM user_profiles WHERE user_id=?`, userID).
		Scan(&p.ID, &p.UserID, &p.Bio, &p.Location, &p.Website, &p.Birthday, &p.Gender, &p.PollCount, &p.VoteCount, &p.CommentCount, &p.FollowerCount, &p.FollowingCount)
	if err == sql.ErrNoRows {
		s.db.Exec(`INSERT INTO user_profiles (user_id) VALUES (?)`, userID)
		return s.GetByUserID(userID)
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) Update(userID int64, req *UpdateProfileRequest) error {
	var count int
	s.db.QueryRow(`SELECT COUNT(*) FROM user_profiles WHERE user_id=?`, userID).Scan(&count)
	if count == 0 {
		s.db.Exec(`INSERT INTO user_profiles (user_id, bio, location, website, birthday, gender) VALUES (?, ?, ?, ?, ?, ?)`,
			userID, req.Bio, req.Location, req.Website, req.Birthday, req.Gender)
		return nil
	}
	_, err := s.db.Exec(`UPDATE user_profiles SET bio=?, location=?, website=?, birthday=?, gender=?, updated_at=CURRENT_TIMESTAMP WHERE user_id=?`,
		req.Bio, req.Location, req.Website, req.Birthday, req.Gender, userID)
	return err
}

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) GetProfile(c *gin.Context) {
	userID := server.GetIntParam(c, "user_id")
	if userID == 0 {
		userID = server.GetUserID(c)
	}
	profile, err := h.store.GetByUserID(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, profile)
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	if err := h.store.Update(userID, &req); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	profile, _ := h.store.GetByUserID(userID)
	response.Success(c, profile)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	handler := NewHandler(store)

	api.GET("/profiles/:user_id", handler.GetProfile)

	auth := api.Group("/profile").Use(server.AuthMiddleware(cfg))
	{
		auth.GET("", handler.GetProfile)
		auth.PUT("", handler.UpdateProfile)
	}
}
