package poll

import (
	"errors"
	"time"

	"voting-system_zzl/core/config"
)

type Service struct {
	store *Store
	cfg   *config.Config
}

func NewService(store *Store, cfg *config.Config) *Service {
	return &Service{store: store, cfg: cfg}
}

func (svc *Service) Create(userID int64, req *CreatePollRequest) (*Poll, error) {
	if len(req.Options) < 2 {
		return nil, errors.New("至少需要2个选项")
	}
	if req.MaxChoices < 1 {
		req.MaxChoices = 1
	}
	if req.MaxChoices > len(req.Options) {
		req.MaxChoices = len(req.Options)
	}

	var startTime, endTime *time.Time
	if req.StartTime != "" {
		t, err := time.Parse(time.RFC3339, req.StartTime)
		if err == nil {
			startTime = &t
		}
	}
	if req.EndTime != "" {
		t, err := time.Parse(time.RFC3339, req.EndTime)
		if err == nil {
			endTime = &t
		}
	}

	poll := &Poll{
		UserID:       userID,
		Title:        req.Title,
		Description:  req.Description,
		Cover:        req.Cover,
		PollType:     req.PollType,
		IsAnonymous:  req.IsAnonymous,
		MaxChoices:   req.MaxChoices,
		RequireLogin: req.RequireLogin,
		AllowComment: req.AllowComment,
		ShowResult:   req.ShowResult,
		ShowVoter:    req.ShowVoter,
		Status:       1,
		StartTime:    startTime,
		EndTime:      endTime,
	}

	pollID, err := svc.store.Create(poll)
	if err != nil {
		return nil, err
	}

	for i, opt := range req.Options {
		option := &Option{
			PollID:    pollID,
			Content:   opt.Content,
			Image:     opt.Image,
			SortOrder: i,
		}
		if err := svc.store.CreateOption(option); err != nil {
			return nil, err
		}
	}

	if len(req.Tags) > 0 {
		tagIDs := []int64{}
		for _, tagName := range req.Tags {
			var tagID int64
			svc.store.db.QueryRow(`SELECT id FROM tags WHERE name=?`, tagName).Scan(&tagID)
			if tagID == 0 {
				result, err := svc.store.db.Exec(`INSERT INTO tags (name) VALUES (?)`, tagName)
				if err == nil {
					tagID, _ = result.LastInsertId()
				}
			}
			if tagID > 0 {
				tagIDs = append(tagIDs, tagID)
			}
		}
		svc.store.AddPollTags(pollID, tagIDs)
	}

	return svc.store.GetByID(pollID)
}

func (svc *Service) GetByID(id int64, userID int64) (*Poll, error) {
	poll, err := svc.store.GetByID(id)
	if err != nil {
		return nil, err
	}
	if poll == nil {
		return nil, errors.New("投票不存在")
	}

	svc.store.IncrementView(id)
	poll.ViewCount++

	poll.Tags, _ = svc.store.GetPollTags(id)
	poll.Author, _ = svc.store.GetAuthor(poll.UserID)

	if userID > 0 {
		voted, _ := svc.store.HasVoted(id, userID)
		poll.IsVoted = voted
	}

	totalVotes := 0
	for _, opt := range poll.Options {
		totalVotes += opt.VoteCount
	}
	for _, opt := range poll.Options {
		if totalVotes > 0 {
			opt.Percent = float64(opt.VoteCount) / float64(totalVotes) * 100
		}
	}

	return poll, nil
}

func (svc *Service) Update(id int64, userID int64, req *UpdatePollRequest) (*Poll, error) {
	poll, err := svc.store.GetByID(id)
	if err != nil {
		return nil, err
	}
	if poll == nil {
		return nil, errors.New("投票不存在")
	}
	if poll.UserID != userID {
		return nil, errors.New("无权修改")
	}
	if err := svc.store.Update(id, req); err != nil {
		return nil, err
	}
	return svc.store.GetByID(id)
}

func (svc *Service) Delete(id int64, userID int64, role string) error {
	poll, err := svc.store.GetByID(id)
	if err != nil {
		return err
	}
	if poll == nil {
		return errors.New("投票不存在")
	}
	if poll.UserID != userID && role != "admin" {
		return errors.New("无权删除")
	}
	return svc.store.Delete(id)
}

func (svc *Service) UpdateStatus(id int64, status int) error {
	return svc.store.UpdateStatus(id, status)
}

func (svc *Service) List(filter *PollListFilter) ([]*Poll, int64, error) {
	return svc.store.List(filter)
}
