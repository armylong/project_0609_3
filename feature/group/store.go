package group

import (
	"database/sql"
	"errors"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(g *PollGroup) (int64, error) {
	result, err := s.db.Exec(`INSERT INTO poll_groups (user_id, name, description, cover, is_public, status) VALUES (?, ?, ?, ?, ?, 1)`,
		g.UserID, g.Name, g.Description, g.Cover, g.IsPublic)
	if err != nil {
		return 0, err
	}
	id, _ := result.LastInsertId()
	s.db.Exec(`INSERT INTO group_members (group_id, user_id, role) VALUES (?, ?, 'owner')`, id, g.UserID)
	s.db.Exec(`UPDATE poll_groups SET member_count=1 WHERE id=?`, id)
	return id, nil
}

func (s *Store) GetByID(id int64) (*PollGroup, error) {
	g := &PollGroup{}
	err := s.db.QueryRow(`SELECT id, user_id, name, description, cover, is_public, poll_count, member_count, status, created_at, updated_at FROM poll_groups WHERE id=?`, id).
		Scan(&g.ID, &g.UserID, &g.Name, &g.Description, &g.Cover, &g.IsPublic, &g.PollCount, &g.MemberCount, &g.Status, &g.CreatedAt, &g.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return g, err
}

func (s *Store) List(keyword string, page, pageSize int) ([]*PollGroup, int64, error) {
	var total int64
	query := `SELECT COUNT(*) FROM poll_groups WHERE is_public=1 AND status=1`
	args := []interface{}{}
	if keyword != "" {
		query += ` AND name LIKE ?`
		args = append(args, "%"+keyword+"%")
	}
	s.db.QueryRow(query, args...).Scan(&total)

	query = `SELECT id, user_id, name, description, cover, is_public, poll_count, member_count, status, created_at, updated_at FROM poll_groups WHERE is_public=1 AND status=1`
	if keyword != "" {
		query += ` AND name LIKE ?`
	}
	query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	groups := []*PollGroup{}
	for rows.Next() {
		g := &PollGroup{}
		err := rows.Scan(&g.ID, &g.UserID, &g.Name, &g.Description, &g.Cover, &g.IsPublic, &g.PollCount, &g.MemberCount, &g.Status, &g.CreatedAt, &g.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		groups = append(groups, g)
	}
	return groups, total, nil
}

func (s *Store) JoinGroup(groupID, userID int64) error {
	var count int
	s.db.QueryRow(`SELECT COUNT(*) FROM group_members WHERE group_id=? AND user_id=?`, groupID, userID).Scan(&count)
	if count > 0 {
		return errors.New("已经是成员")
	}
	s.db.Exec(`INSERT INTO group_members (group_id, user_id, role) VALUES (?, ?, 'member')`, groupID, userID)
	s.db.Exec(`UPDATE poll_groups SET member_count=member_count+1 WHERE id=?`, groupID)
	return nil
}

func (s *Store) LeaveGroup(groupID, userID int64) error {
	g, _ := s.GetByID(groupID)
	if g != nil && g.UserID == userID {
		return errors.New("群主不能退出")
	}
	result, _ := s.db.Exec(`DELETE FROM group_members WHERE group_id=? AND user_id=?`, groupID, userID)
	if affected, _ := result.RowsAffected(); affected > 0 {
		s.db.Exec(`UPDATE poll_groups SET member_count=member_count-1 WHERE id=? AND member_count>0`, groupID)
	}
	return nil
}

func (s *Store) AddPoll(groupID, pollID int64) error {
	s.db.Exec(`INSERT OR IGNORE INTO group_polls (group_id, poll_id) VALUES (?, ?)`, groupID, pollID)
	s.db.Exec(`UPDATE poll_groups SET poll_count=poll_count+1 WHERE id=?`, groupID)
	return nil
}

func (s *Store) RemovePoll(groupID, pollID int64) error {
	s.db.Exec(`DELETE FROM group_polls WHERE group_id=? AND poll_id=?`, groupID, pollID)
	s.db.Exec(`UPDATE poll_groups SET poll_count=poll_count-1 WHERE id=? AND poll_count>0`, groupID)
	return nil
}

func (s *Store) GetGroupPolls(groupID int64, page, pageSize int) ([]int64, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM group_polls WHERE group_id=?`, groupID).Scan(&total)

	rows, err := s.db.Query(`SELECT poll_id FROM group_polls WHERE group_id=? LIMIT ? OFFSET ?`, groupID, pageSize, (page-1)*pageSize)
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

func (s *Store) GetMyGroups(userID int64, page, pageSize int) ([]*PollGroup, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM group_members WHERE user_id=?`, userID).Scan(&total)

	rows, err := s.db.Query(`SELECT g.id, g.user_id, g.name, g.description, g.cover, g.is_public, g.poll_count, g.member_count, g.status, g.created_at, g.updated_at FROM poll_groups g INNER JOIN group_members gm ON g.id=gm.group_id WHERE gm.user_id=? ORDER BY g.created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	groups := []*PollGroup{}
	for rows.Next() {
		g := &PollGroup{}
		err := rows.Scan(&g.ID, &g.UserID, &g.Name, &g.Description, &g.Cover, &g.IsPublic, &g.PollCount, &g.MemberCount, &g.Status, &g.CreatedAt, &g.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		groups = append(groups, g)
	}
	return groups, total, nil
}

func (s *Store) Delete(id int64) error {
	_, err := s.db.Exec(`DELETE FROM poll_groups WHERE id=?`, id)
	return err
}
