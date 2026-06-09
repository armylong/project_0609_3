package user

import (
	"database/sql"
	"fmt"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(user *User) error {
	_, err := s.db.Exec(`INSERT INTO users (username, password, nickname, email, phone, role, status) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		user.Username, user.Password, user.Nickname, user.Email, user.Phone, user.Role, user.Status)
	if err != nil {
		return fmt.Errorf("创建用户失败: %w", err)
	}
	return nil
}

func (s *Store) GetByID(id int64) (*User, error) {
	user := &User{}
	err := s.db.QueryRow(`SELECT id, username, password, nickname, avatar, email, phone, role, status, created_at, updated_at FROM users WHERE id = ?`, id).
		Scan(&user.ID, &user.Username, &user.Password, &user.Nickname, &user.Avatar, &user.Email, &user.Phone, &user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Store) GetByUsername(username string) (*User, error) {
	user := &User{}
	err := s.db.QueryRow(`SELECT id, username, password, nickname, avatar, email, phone, role, status, created_at, updated_at FROM users WHERE username = ?`, username).
		Scan(&user.ID, &user.Username, &user.Password, &user.Nickname, &user.Avatar, &user.Email, &user.Phone, &user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Store) UpdateProfile(id int64, nickname, avatar, email, phone string) error {
	_, err := s.db.Exec(`UPDATE users SET nickname=?, avatar=?, email=?, phone=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		nickname, avatar, email, phone, id)
	return err
}

func (s *Store) UpdatePassword(id int64, password string) error {
	_, err := s.db.Exec(`UPDATE users SET password=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, password, id)
	return err
}

func (s *Store) UpdateStatus(id int64, status int) error {
	_, err := s.db.Exec(`UPDATE users SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, status, id)
	return err
}

func (s *Store) List(keyword string, page, pageSize int) ([]*User, int64, error) {
	var total int64
	query := `SELECT COUNT(*) FROM users WHERE 1=1`
	args := []interface{}{}
	if keyword != "" {
		query += ` AND (username LIKE ? OR nickname LIKE ? OR email LIKE ?)`
		args = append(args, "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	s.db.QueryRow(query, args...).Scan(&total)

	query = `SELECT id, username, nickname, avatar, email, phone, role, status, created_at, updated_at FROM users WHERE 1=1`
	if keyword != "" {
		query += ` AND (username LIKE ? OR nickname LIKE ? OR email LIKE ?)`
	}
	query += ` ORDER BY id DESC LIMIT ? OFFSET ?`
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []*User{}
	for rows.Next() {
		user := &User{}
		err := rows.Scan(&user.ID, &user.Username, &user.Nickname, &user.Avatar, &user.Email, &user.Phone, &user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}
	return users, total, nil
}
