package poll

import (
	"database/sql"
	"fmt"
	"strings"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(poll *Poll) (int64, error) {
	result, err := s.db.Exec(`INSERT INTO polls (user_id, title, description, cover, poll_type, is_anonymous, max_choices, require_login, allow_comment, show_result, show_voter, status, start_time, end_time) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		poll.UserID, poll.Title, poll.Description, poll.Cover, poll.PollType, poll.IsAnonymous, poll.MaxChoices, poll.RequireLogin, poll.AllowComment, poll.ShowResult, poll.ShowVoter, poll.Status, poll.StartTime, poll.EndTime)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) CreateOption(opt *Option) error {
	_, err := s.db.Exec(`INSERT INTO poll_options (poll_id, content, image, sort_order) VALUES (?, ?, ?, ?)`,
		opt.PollID, opt.Content, opt.Image, opt.SortOrder)
	return err
}

func (s *Store) GetByID(id int64) (*Poll, error) {
	poll := &Poll{}
	err := s.db.QueryRow(`SELECT id, user_id, title, description, cover, poll_type, is_anonymous, max_choices, require_login, allow_comment, show_result, show_voter, status, start_time, end_time, view_count, vote_count, created_at, updated_at FROM polls WHERE id = ?`, id).
		Scan(&poll.ID, &poll.UserID, &poll.Title, &poll.Description, &poll.Cover, &poll.PollType, &poll.IsAnonymous, &poll.MaxChoices, &poll.RequireLogin, &poll.AllowComment, &poll.ShowResult, &poll.ShowVoter, &poll.Status, &poll.StartTime, &poll.EndTime, &poll.ViewCount, &poll.VoteCount, &poll.CreatedAt, &poll.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	poll.Options, _ = s.GetOptions(poll.ID)
	return poll, nil
}

func (s *Store) GetOptions(pollID int64) ([]*Option, error) {
	rows, err := s.db.Query(`SELECT id, poll_id, content, image, sort_order, vote_count, created_at FROM poll_options WHERE poll_id = ? ORDER BY sort_order ASC`, pollID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	options := []*Option{}
	for rows.Next() {
		opt := &Option{}
		err := rows.Scan(&opt.ID, &opt.PollID, &opt.Content, &opt.Image, &opt.SortOrder, &opt.VoteCount, &opt.CreatedAt)
		if err != nil {
			return nil, err
		}
		options = append(options, opt)
	}
	return options, nil
}

func (s *Store) Update(id int64, poll *UpdatePollRequest) error {
	sets := []string{}
	args := []interface{}{}

	if poll.Title != "" {
		sets = append(sets, "title=?")
		args = append(args, poll.Title)
	}
	if poll.Description != "" {
		sets = append(sets, "description=?")
		args = append(args, poll.Description)
	}
	sets = append(sets, "cover=?", "is_anonymous=?", "max_choices=?", "allow_comment=?", "show_result=?", "show_voter=?")
	args = append(args, poll.Cover, poll.IsAnonymous, poll.MaxChoices, poll.AllowComment, poll.ShowResult, poll.ShowVoter)

	sets = append(sets, "updated_at=CURRENT_TIMESTAMP")
	args = append(args, id)

	query := fmt.Sprintf("UPDATE polls SET %s WHERE id=?", strings.Join(sets, ","))
	_, err := s.db.Exec(query, args...)
	return err
}

func (s *Store) UpdateStatus(id int64, status int) error {
	_, err := s.db.Exec(`UPDATE polls SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, status, id)
	return err
}

func (s *Store) IncrementView(id int64) error {
	_, err := s.db.Exec(`UPDATE polls SET view_count=view_count+1 WHERE id=?`, id)
	return err
}

func (s *Store) IncrementVote(id int64, count int) error {
	_, err := s.db.Exec(`UPDATE polls SET vote_count=vote_count+? WHERE id=?`, count, id)
	return err
}

func (s *Store) IncrementOptionVote(optionID int64) error {
	_, err := s.db.Exec(`UPDATE poll_options SET vote_count=vote_count+1 WHERE id=?`, optionID)
	return err
}

func (s *Store) List(filter *PollListFilter) ([]*Poll, int64, error) {
	var total int64
	where := "WHERE 1=1"
	args := []interface{}{}

	if filter.Keyword != "" {
		where += " AND (p.title LIKE ? OR p.description LIKE ?)"
		args = append(args, "%"+filter.Keyword+"%", "%"+filter.Keyword+"%")
	}
	if filter.TagID > 0 {
		where += " AND EXISTS (SELECT 1 FROM poll_tags pt WHERE pt.poll_id=p.id AND pt.tag_id=?)"
		args = append(args, filter.TagID)
	}
	if filter.Status >= 0 {
		where += " AND p.status=?"
		args = append(args, filter.Status)
	}
	if filter.UserID > 0 {
		where += " AND p.user_id=?"
		args = append(args, filter.UserID)
	}

	s.db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM polls p %s", where), args...).Scan(&total)

	orderBy := "p.created_at DESC"
	switch filter.SortBy {
	case "hot":
		orderBy = "p.vote_count DESC"
	case "views":
		orderBy = "p.view_count DESC"
	}

	query := fmt.Sprintf(`SELECT p.id, p.user_id, p.title, p.description, p.cover, p.poll_type, p.is_anonymous, p.max_choices, p.require_login, p.allow_comment, p.show_result, p.show_voter, p.status, p.start_time, p.end_time, p.view_count, p.vote_count, p.created_at, p.updated_at FROM polls p %s ORDER BY %s LIMIT ? OFFSET ?`, where, orderBy)
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	polls := []*Poll{}
	for rows.Next() {
		poll := &Poll{}
		err := rows.Scan(&poll.ID, &poll.UserID, &poll.Title, &poll.Description, &poll.Cover, &poll.PollType, &poll.IsAnonymous, &poll.MaxChoices, &poll.RequireLogin, &poll.AllowComment, &poll.ShowResult, &poll.ShowVoter, &poll.Status, &poll.StartTime, &poll.EndTime, &poll.ViewCount, &poll.VoteCount, &poll.CreatedAt, &poll.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		polls = append(polls, poll)
	}
	return polls, total, nil
}

func (s *Store) Delete(id int64) error {
	_, err := s.db.Exec(`DELETE FROM polls WHERE id=?`, id)
	return err
}

func (s *Store) AddPollTags(pollID int64, tagIDs []int64) error {
	for _, tagID := range tagIDs {
		s.db.Exec(`INSERT OR IGNORE INTO poll_tags (poll_id, tag_id) VALUES (?, ?)`, pollID, tagID)
		s.db.Exec(`UPDATE tags SET usage_count=usage_count+1 WHERE id=?`, tagID)
	}
	return nil
}

func (s *Store) GetPollTags(pollID int64) ([]*Tag, error) {
	rows, err := s.db.Query(`SELECT t.id, t.name, t.usage_count, t.created_at FROM tags t INNER JOIN poll_tags pt ON t.id=pt.tag_id WHERE pt.poll_id=?`, pollID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := []*Tag{}
	for rows.Next() {
		tag := &Tag{}
		err := rows.Scan(&tag.ID, &tag.Name, &tag.UsageCount, &tag.CreatedAt)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

func (s *Store) GetAuthor(userID int64) (*Author, error) {
	author := &Author{}
	err := s.db.QueryRow(`SELECT id, username, nickname, avatar FROM users WHERE id=?`, userID).
		Scan(&author.ID, &author.Username, &author.Nickname, &author.Avatar)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return author, err
}

func (s *Store) HasVoted(pollID, userID int64) (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM votes WHERE poll_id=? AND user_id=?`, pollID, userID).Scan(&count)
	return count > 0, err
}

func (s *Store) GetPollCountByUser(userID int64) (int, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM polls WHERE user_id=?`, userID).Scan(&count)
	return count, err
}
