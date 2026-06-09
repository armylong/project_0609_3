package comment

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
)

type Comment struct {
	ID        int64     `json:"id"`
	PollID    int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	ParentID  int64     `json:"parent_id"`
	Content   string    `json:"content"`
	LikeCount int       `json:"like_count"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Author    *Author   `json:"author,omitempty"`
	Replies   []*Comment `json:"replies,omitempty"`
	IsLiked   bool      `json:"is_liked,omitempty"`
}

type Author struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

type CreateCommentRequest struct {
	PollID   int64  `json:"id" validate:"required"`
	ParentID int64  `json:"parent_id"`
	Content  string `json:"content" validate:"required"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(comment *Comment) (int64, error) {
	result, err := s.db.Exec(`INSERT INTO comments (poll_id, user_id, parent_id, content) VALUES (?, ?, ?, ?)`,
		comment.PollID, comment.UserID, comment.ParentID, comment.Content)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) GetByPollID(pollID int64, page, pageSize int) ([]*Comment, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM comments WHERE poll_id=? AND parent_id=0 AND status=1`, pollID).Scan(&total)

	rows, err := s.db.Query(`SELECT c.id, c.poll_id, c.user_id, c.parent_id, c.content, c.like_count, c.status, c.created_at, c.updated_at FROM comments c WHERE c.poll_id=? AND c.parent_id=0 AND c.status=1 ORDER BY c.created_at DESC LIMIT ? OFFSET ?`, pollID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	comments := []*Comment{}
	for rows.Next() {
		c := &Comment{}
		err := rows.Scan(&c.ID, &c.PollID, &c.UserID, &c.ParentID, &c.Content, &c.LikeCount, &c.Status, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		comments = append(comments, c)
	}
	return comments, total, nil
}

func (s *Store) GetReplies(parentID int64) ([]*Comment, error) {
	rows, err := s.db.Query(`SELECT id, poll_id, user_id, parent_id, content, like_count, status, created_at, updated_at FROM comments WHERE parent_id=? AND status=1 ORDER BY created_at ASC`, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	replies := []*Comment{}
	for rows.Next() {
		c := &Comment{}
		err := rows.Scan(&c.ID, &c.PollID, &c.UserID, &c.ParentID, &c.Content, &c.LikeCount, &c.Status, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		replies = append(replies, c)
	}
	return replies, nil
}

func (s *Store) LikeComment(commentID, userID int64) error {
	var count int
	s.db.QueryRow(`SELECT COUNT(*) FROM comment_likes WHERE comment_id=? AND user_id=?`, commentID, userID).Scan(&count)
	if count > 0 {
		return errors.New("已经点赞过了")
	}
	s.db.Exec(`INSERT INTO comment_likes (comment_id, user_id) VALUES (?, ?)`, commentID, userID)
	_, err := s.db.Exec(`UPDATE comments SET like_count=like_count+1 WHERE id=?`, commentID)
	return err
}

func (s *Store) UnlikeComment(commentID, userID int64) error {
	result, _ := s.db.Exec(`DELETE FROM comment_likes WHERE comment_id=? AND user_id=?`, commentID, userID)
	if affected, _ := result.RowsAffected(); affected > 0 {
		s.db.Exec(`UPDATE comments SET like_count=like_count-1 WHERE id=? AND like_count>0`, commentID)
	}
	return nil
}

func (s *Store) Delete(id int64) error {
	_, err := s.db.Exec(`UPDATE comments SET status=0 WHERE id=?`, id)
	return err
}

func (s *Store) GetAuthor(userID int64) *Author {
	author := &Author{}
	err := s.db.QueryRow(`SELECT id, nickname, avatar FROM users WHERE id=?`, userID).Scan(&author.ID, &author.Nickname, &author.Avatar)
	if err != nil {
		return &Author{ID: userID, Nickname: "匿名用户"}
	}
	return author
}

func (s *Store) HasLiked(commentID, userID int64) bool {
	var count int
	s.db.QueryRow(`SELECT COUNT(*) FROM comment_likes WHERE comment_id=? AND user_id=?`, commentID, userID).Scan(&count)
	return count > 0
}

type Service struct {
	store *Store
	cfg   *config.Config
}

func NewService(store *Store, cfg *config.Config) *Service {
	return &Service{store: store, cfg: cfg}
}

func (svc *Service) Create(userID int64, req *CreateCommentRequest) (*Comment, error) {
	if req.Content == "" {
		return nil, errors.New("评论内容不能为空")
	}
	comment := &Comment{
		PollID:   req.PollID,
		UserID:   userID,
		ParentID: req.ParentID,
		Content:  req.Content,
		Status:   1,
	}
	id, err := svc.store.Create(comment)
	if err != nil {
		return nil, err
	}
	comment.ID = id
	comment.Author = svc.store.GetAuthor(userID)
	return comment, nil
}

func (svc *Service) GetByPollID(pollID int64, page, pageSize int, userID int64) ([]*Comment, int64, error) {
	comments, total, err := svc.store.GetByPollID(pollID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	for _, c := range comments {
		c.Author = svc.store.GetAuthor(c.UserID)
		c.Replies, _ = svc.store.GetReplies(c.ID)
		for _, r := range c.Replies {
			r.Author = svc.store.GetAuthor(r.UserID)
		}
		if userID > 0 {
			c.IsLiked = svc.store.HasLiked(c.ID, userID)
		}
	}
	return comments, total, nil
}

func (svc *Service) Like(commentID, userID int64) error {
	return svc.store.LikeComment(commentID, userID)
}

func (svc *Service) Unlike(commentID, userID int64) error {
	return svc.store.UnlikeComment(commentID, userID)
}

func (svc *Service) Delete(id int64, userID int64, role string) error {
	return svc.store.Delete(id)
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	comment, err := h.svc.Create(userID, &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(c, comment)
}

func (h *Handler) GetByPollID(c *gin.Context) {
	pollID := server.GetIntParam(c, "id")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	userID := server.GetUserID(c)
	comments, total, err := h.svc.GetByPollID(pollID, page, pageSize, userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, comments, total, page, pageSize)
}

func (h *Handler) Like(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)
	if err := h.svc.Like(id, userID); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *Handler) Unlike(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)
	h.svc.Unlike(id, userID)
	response.Success(c, nil)
}

func (h *Handler) Delete(c *gin.Context) {
	id := server.GetIntParam(c, "id")
	userID := server.GetUserID(c)
	role := server.GetRole(c)
	if err := h.svc.Delete(id, userID, role); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, nil)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	store := NewStore(db)
	svc := NewService(store, cfg)
	handler := NewHandler(svc)

	api.GET("/polls/:id/comments", handler.GetByPollID)

	auth := api.Group("").Use(server.AuthMiddleware(cfg))
	{
		auth.POST("/comments", handler.Create)
		auth.POST("/comments/:id/like", handler.Like)
		auth.DELETE("/comments/:id/like", handler.Unlike)
		auth.DELETE("/comments/:id", handler.Delete)
	}
}
