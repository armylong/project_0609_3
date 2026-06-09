package template

import "database/sql"

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(t *PollTemplate) (int64, error) {
	result, err := s.db.Exec(`INSERT INTO poll_templates (user_id, name, description, category, content, is_public, status) VALUES (?, ?, ?, ?, ?, ?, 1)`,
		t.UserID, t.Name, t.Description, t.Category, t.Content, t.IsPublic)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) GetByID(id int64) (*PollTemplate, error) {
	t := &PollTemplate{}
	err := s.db.QueryRow(`SELECT id, user_id, name, description, category, content, is_public, use_count, status, created_at, updated_at FROM poll_templates WHERE id=?`, id).
		Scan(&t.ID, &t.UserID, &t.Name, &t.Description, &t.Category, &t.Content, &t.IsPublic, &t.UseCount, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return t, err
}

func (s *Store) List(category string, page, pageSize int) ([]*PollTemplate, int64, error) {
	var total int64
	query := `SELECT COUNT(*) FROM poll_templates WHERE is_public=1 AND status=1`
	args := []interface{}{}
	if category != "" {
		query += ` AND category=?`
		args = append(args, category)
	}
	s.db.QueryRow(query, args...).Scan(&total)

	query = `SELECT id, user_id, name, description, category, is_public, use_count, status, created_at, updated_at FROM poll_templates WHERE is_public=1 AND status=1`
	if category != "" {
		query += ` AND category=?`
	}
	query += ` ORDER BY use_count DESC, created_at DESC LIMIT ? OFFSET ?`
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	templates := []*PollTemplate{}
	for rows.Next() {
		t := &PollTemplate{}
		err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.Description, &t.Category, &t.IsPublic, &t.UseCount, &t.Status, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		templates = append(templates, t)
	}
	return templates, total, nil
}

func (s *Store) GetMyTemplates(userID int64, page, pageSize int) ([]*PollTemplate, int64, error) {
	var total int64
	s.db.QueryRow(`SELECT COUNT(*) FROM poll_templates WHERE user_id=?`, userID).Scan(&total)

	rows, err := s.db.Query(`SELECT id, user_id, name, description, category, is_public, use_count, status, created_at, updated_at FROM poll_templates WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	templates := []*PollTemplate{}
	for rows.Next() {
		t := &PollTemplate{}
		err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.Description, &t.Category, &t.IsPublic, &t.UseCount, &t.Status, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		templates = append(templates, t)
	}
	return templates, total, nil
}

func (s *Store) Update(id int64, t *PollTemplate) error {
	_, err := s.db.Exec(`UPDATE poll_templates SET name=?, description=?, category=?, content=?, is_public=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		t.Name, t.Description, t.Category, t.Content, t.IsPublic, id)
	return err
}

func (s *Store) Delete(id int64) error {
	_, err := s.db.Exec(`DELETE FROM poll_templates WHERE id=?`, id)
	return err
}

func (s *Store) IncrementUse(id int64) error {
	_, err := s.db.Exec(`UPDATE poll_templates SET use_count=use_count+1 WHERE id=?`, id)
	return err
}

func (s *Store) GetCategories() ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT category FROM poll_templates WHERE category!='' AND is_public=1 AND status=1 ORDER BY category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []string{}
	for rows.Next() {
		var cat string
		rows.Scan(&cat)
		categories = append(categories, cat)
	}
	return categories, nil
}
