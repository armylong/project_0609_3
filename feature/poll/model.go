package poll

import "time"

type Poll struct {
	ID           int64      `json:"id"`
	UserID       int64      `json:"user_id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Cover        string     `json:"cover"`
	PollType     int        `json:"poll_type"`
	IsAnonymous  int        `json:"is_anonymous"`
	MaxChoices   int        `json:"max_choices"`
	RequireLogin int        `json:"require_login"`
	AllowComment int        `json:"allow_comment"`
	ShowResult   int        `json:"show_result"`
	ShowVoter    int        `json:"show_voter"`
	Status       int        `json:"status"`
	StartTime    *time.Time `json:"start_time"`
	EndTime      *time.Time `json:"end_time"`
	ViewCount    int        `json:"view_count"`
	VoteCount    int        `json:"vote_count"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	Options      []*Option  `json:"options,omitempty"`
	Tags         []*Tag     `json:"tags,omitempty"`
	Author       *Author    `json:"author,omitempty"`
	IsVoted      bool       `json:"is_voted,omitempty"`
	IsFavorited  bool       `json:"is_favorited,omitempty"`
}

type Option struct {
	ID        int64     `json:"id"`
	PollID    int64     `json:"poll_id"`
	Content   string    `json:"content"`
	Image     string    `json:"image"`
	SortOrder int       `json:"sort_order"`
	VoteCount int       `json:"vote_count"`
	CreatedAt time.Time `json:"created_at"`
	Percent   float64   `json:"percent,omitempty"`
}

type Tag struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	UsageCount int       `json:"usage_count"`
	CreatedAt  time.Time `json:"created_at"`
}

type Author struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

type CreatePollRequest struct {
	Title        string          `json:"title" validate:"required"`
	Description  string          `json:"description"`
	Cover        string          `json:"cover"`
	PollType     int             `json:"poll_type"`
	IsAnonymous  int             `json:"is_anonymous"`
	MaxChoices   int             `json:"max_choices"`
	RequireLogin int             `json:"require_login"`
	AllowComment int             `json:"allow_comment"`
	ShowResult   int             `json:"show_result"`
	ShowVoter    int             `json:"show_voter"`
	StartTime    string          `json:"start_time"`
	EndTime      string          `json:"end_time"`
	Options      []OptionInput   `json:"options" validate:"required,min=2"`
	Tags         []string        `json:"tags"`
}

type OptionInput struct {
	Content   string `json:"content" validate:"required"`
	Image     string `json:"image"`
	SortOrder int    `json:"sort_order"`
}

type UpdatePollRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	Cover        string `json:"cover"`
	IsAnonymous  int    `json:"is_anonymous"`
	MaxChoices   int    `json:"max_choices"`
	AllowComment int    `json:"allow_comment"`
	ShowResult   int    `json:"show_result"`
	ShowVoter    int    `json:"show_voter"`
	StartTime    string `json:"start_time"`
	EndTime      string `json:"end_time"`
}

type PollListFilter struct {
	Keyword  string
	TagID    int64
	Status   int
	UserID   int64
	SortBy   string
	Page     int
	PageSize int
}
