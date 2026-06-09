package vote

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"voting-system_zzl/core/config"
	"voting-system_zzl/core/response"
	"voting-system_zzl/core/server"
	"voting-system_zzl/feature/poll"
)

type Vote struct {
	ID          int64     `json:"id"`
	PollID      int64     `json:"poll_id"`
	OptionID    int64     `json:"option_id"`
	UserID      int64     `json:"user_id"`
	Fingerprint string    `json:"fingerprint"`
	IPAddress   string    `json:"ip_address"`
	CreatedAt   time.Time `json:"created_at"`
}

type VoteRequest struct {
	PollID   int64   `json:"poll_id" validate:"required"`
	OptionID int64   `json:"option_id" validate:"required"`
}

type BatchVoteRequest struct {
	PollID    int64   `json:"poll_id" validate:"required"`
	OptionIDs []int64 `json:"option_ids" validate:"required,min=1"`
}

type Store struct {
	db       *sql.DB
	pollStore *poll.Store
}

func NewStore(db *sql.DB, pollStore *poll.Store) *Store {
	return &Store{db: db, pollStore: pollStore}
}

func (s *Store) Create(vote *Vote) error {
	_, err := s.db.Exec(`INSERT INTO votes (poll_id, option_id, user_id, fingerprint, ip_address) VALUES (?, ?, ?, ?, ?)`,
		vote.PollID, vote.OptionID, vote.UserID, vote.Fingerprint, vote.IPAddress)
	return err
}

func (s *Store) HasVoted(pollID, userID int64) (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM votes WHERE poll_id=? AND user_id=?`, pollID, userID).Scan(&count)
	return count > 0, err
}

func (s *Store) GetVotesByPoll(pollID int64, page, pageSize int) ([]*Vote, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM votes WHERE poll_id=?`, pollID).Scan(&total)

	rows, err := s.db.Query(`SELECT id, poll_id, option_id, user_id, fingerprint, ip_address, created_at FROM votes WHERE poll_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, pollID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	votes := []*Vote{}
	for rows.Next() {
		v := &Vote{}
		err := rows.Scan(&v.ID, &v.PollID, &v.OptionID, &v.UserID, &v.Fingerprint, &v.IPAddress, &v.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		votes = append(votes, v)
	}
	return votes, total, nil
}

func (s *Store) GetVotesByUser(userID int64, page, pageSize int) ([]*Vote, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM votes WHERE user_id=?`, userID).Scan(&total)

	rows, err := s.db.Query(`SELECT id, poll_id, option_id, user_id, fingerprint, ip_address, created_at FROM votes WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	votes := []*Vote{}
	for rows.Next() {
		v := &Vote{}
		err := rows.Scan(&v.ID, &v.PollID, &v.OptionID, &v.UserID, &v.Fingerprint, &v.IPAddress, &v.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		votes = append(votes, v)
	}
	return votes, total, nil
}

type Service struct {
	store *Store
	cfg   *config.Config
}

func NewService(store *Store, cfg *config.Config) *Service {
	return &Service{store: store, cfg: cfg}
}

func (svc *Service) Vote(userID int64, req *VoteRequest, ip string) error {
	pollData, err := svc.store.pollStore.GetByID(req.PollID)
	if err != nil {
		return err
	}
	if pollData == nil {
		return errors.New("投票不存在")
	}
	if pollData.Status != 1 {
		return errors.New("投票未开放")
	}
	if pollData.EndTime != nil && time.Now().After(*pollData.EndTime) {
		return errors.New("投票已结束")
	}
	if pollData.RequireLogin == 1 && userID == 0 {
		return errors.New("需要登录才能投票")
	}

	voted, err := svc.store.HasVoted(req.PollID, userID)
	if err != nil {
		return err
	}
	if voted {
		return errors.New("已经投过票了")
	}

	vote := &Vote{
		PollID:    req.PollID,
		OptionID:  req.OptionID,
		UserID:    userID,
		IPAddress: ip,
	}
	if err := svc.store.Create(vote); err != nil {
		return err
	}

	svc.store.pollStore.IncrementOptionVote(req.OptionID)
	svc.store.pollStore.IncrementVote(req.PollID, 1)

	return nil
}

func (svc *Service) BatchVote(userID int64, req *BatchVoteRequest, ip string) error {
	pollData, err := svc.store.pollStore.GetByID(req.PollID)
	if err != nil {
		return err
	}
	if pollData == nil {
		return errors.New("投票不存在")
	}
	if pollData.MaxChoices < len(req.OptionIDs) {
		return errors.New("超过最大选择数")
	}

	voted, err := svc.store.HasVoted(req.PollID, userID)
	if err != nil {
		return err
	}
	if voted {
		return errors.New("已经投过票了")
	}

	for _, optionID := range req.OptionIDs {
		vote := &Vote{PollID: req.PollID, OptionID: optionID, UserID: userID, IPAddress: ip}
		svc.store.Create(vote)
		svc.store.pollStore.IncrementOptionVote(optionID)
	}
	svc.store.pollStore.IncrementVote(req.PollID, len(req.OptionIDs))
	return nil
}

func (svc *Service) GetVotesByPoll(pollID int64, page, pageSize int) ([]*Vote, int64, error) {
	return svc.store.GetVotesByPoll(pollID, page, pageSize)
}

func (svc *Service) GetVotesByUser(userID int64, page, pageSize int) ([]*Vote, int64, error) {
	return svc.store.GetVotesByUser(userID, page, pageSize)
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Vote(c *gin.Context) {
	var req VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	ip := c.ClientIP()
	if err := h.svc.Vote(userID, &req, ip); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, "投票成功")
}

func (h *Handler) BatchVote(c *gin.Context) {
	var req BatchVoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	userID := server.GetUserID(c)
	ip := c.ClientIP()
	if err := h.svc.BatchVote(userID, &req, ip); err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, "投票成功")
}

func (h *Handler) GetVotesByPoll(c *gin.Context) {
	pollID := server.GetIntParam(c, "id")
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	votes, total, err := h.svc.GetVotesByPoll(pollID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, votes, total, page, pageSize)
}

func (h *Handler) GetMyVotes(c *gin.Context) {
	userID := server.GetUserID(c)
	page := server.GetQueryInt(c, "page", 1)
	pageSize := server.GetQueryInt(c, "page_size", 20)
	votes, total, err := h.svc.GetVotesByUser(userID, page, pageSize)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.PageResult(c, votes, total, page, pageSize)
}

func RegisterRoutes(api *gin.RouterGroup, cfg *config.Config, db *sql.DB) {
	pollStore := poll.NewStore(db)
	store := NewStore(db, pollStore)
	svc := NewService(store, cfg)
	handler := NewHandler(svc)

	auth := api.Group("").Use(server.AuthMiddleware(cfg))
	{
		auth.POST("/votes", handler.Vote)
		auth.POST("/votes/batch", handler.BatchVote)
		auth.GET("/votes/mine", handler.GetMyVotes)
	}

	api.GET("/polls/:id/votes", handler.GetVotesByPoll)
}
