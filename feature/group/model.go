package group

import "time"

type PollGroup struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Cover       string    `json:"cover"`
	IsPublic    int       `json:"is_public"`
	PollCount   int       `json:"poll_count"`
	MemberCount int       `json:"member_count"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateGroupRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	Cover       string `json:"cover"`
	IsPublic    int    `json:"is_public"`
}
