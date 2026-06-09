package database

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"

	_ "modernc.org/sqlite"

	"voting-system_zzl/core/config"
)

func InitDB(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open(cfg.Database.Driver, cfg.Database.DSN)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	log.Println("数据库连接成功")
	return db, nil
}

func RunMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username VARCHAR(64) NOT NULL UNIQUE,
			password VARCHAR(256) NOT NULL,
			nickname VARCHAR(64) NOT NULL DEFAULT '',
			avatar VARCHAR(512) NOT NULL DEFAULT '',
			email VARCHAR(128) NOT NULL DEFAULT '',
			phone VARCHAR(20) NOT NULL DEFAULT '',
			role VARCHAR(32) NOT NULL DEFAULT 'user',
			status INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS polls (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			title VARCHAR(256) NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			cover VARCHAR(512) NOT NULL DEFAULT '',
			poll_type INTEGER NOT NULL DEFAULT 0,
			is_anonymous INTEGER NOT NULL DEFAULT 0,
			max_choices INTEGER NOT NULL DEFAULT 1,
			require_login INTEGER NOT NULL DEFAULT 1,
			allow_comment INTEGER NOT NULL DEFAULT 1,
			show_result INTEGER NOT NULL DEFAULT 0,
			show_voter INTEGER NOT NULL DEFAULT 0,
			status INTEGER NOT NULL DEFAULT 0,
			start_time DATETIME,
			end_time DATETIME,
			view_count INTEGER NOT NULL DEFAULT 0,
			vote_count INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS poll_options (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			poll_id INTEGER NOT NULL,
			content VARCHAR(512) NOT NULL,
			image VARCHAR(512) NOT NULL DEFAULT '',
			sort_order INTEGER NOT NULL DEFAULT 0,
			vote_count INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (poll_id) REFERENCES polls(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS votes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			poll_id INTEGER NOT NULL,
			option_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL DEFAULT 0,
			fingerprint VARCHAR(128) NOT NULL DEFAULT '',
			ip_address VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (poll_id) REFERENCES polls(id) ON DELETE CASCADE,
			FOREIGN KEY (option_id) REFERENCES poll_options(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			poll_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL DEFAULT 0,
			parent_id INTEGER NOT NULL DEFAULT 0,
			content TEXT NOT NULL,
			like_count INTEGER NOT NULL DEFAULT 0,
			status INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (poll_id) REFERENCES polls(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS comment_likes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			comment_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(comment_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS tags (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(64) NOT NULL UNIQUE,
			usage_count INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS poll_tags (
			poll_id INTEGER NOT NULL,
			tag_id INTEGER NOT NULL,
			PRIMARY KEY(poll_id, tag_id),
			FOREIGN KEY (poll_id) REFERENCES polls(id) ON DELETE CASCADE,
			FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS reports (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL DEFAULT 0,
			target_type VARCHAR(32) NOT NULL,
			target_id INTEGER NOT NULL,
			reason VARCHAR(32) NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			status INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS notifications (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			title VARCHAR(256) NOT NULL,
			content TEXT NOT NULL DEFAULT '',
			type VARCHAR(32) NOT NULL DEFAULT 'system',
			is_read INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL DEFAULT 0,
			action VARCHAR(64) NOT NULL,
			target_type VARCHAR(32) NOT NULL DEFAULT '',
			target_id INTEGER NOT NULL DEFAULT 0,
			detail TEXT NOT NULL DEFAULT '',
			ip_address VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS poll_stats (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			poll_id INTEGER NOT NULL,
			stat_date DATE NOT NULL,
			view_count INTEGER NOT NULL DEFAULT 0,
			vote_count INTEGER NOT NULL DEFAULT 0,
			comment_count INTEGER NOT NULL DEFAULT 0,
			UNIQUE(poll_id, stat_date),
			FOREIGN KEY (poll_id) REFERENCES polls(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS user_profiles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL UNIQUE,
			bio TEXT NOT NULL DEFAULT '',
			location VARCHAR(128) NOT NULL DEFAULT '',
			website VARCHAR(256) NOT NULL DEFAULT '',
			birthday VARCHAR(32) NOT NULL DEFAULT '',
			gender INTEGER NOT NULL DEFAULT 0,
			poll_count INTEGER NOT NULL DEFAULT 0,
			vote_count INTEGER NOT NULL DEFAULT 0,
			comment_count INTEGER NOT NULL DEFAULT 0,
			follower_count INTEGER NOT NULL DEFAULT 0,
			following_count INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS follows (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			follower_id INTEGER NOT NULL,
			following_id INTEGER NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(follower_id, following_id)
		)`,
		`CREATE TABLE IF NOT EXISTS poll_favorites (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			poll_id INTEGER NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, poll_id)
		)`,
		`CREATE TABLE IF NOT EXISTS poll_groups (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			name VARCHAR(128) NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			cover VARCHAR(512) NOT NULL DEFAULT '',
			is_public INTEGER NOT NULL DEFAULT 1,
			poll_count INTEGER NOT NULL DEFAULT 0,
			member_count INTEGER NOT NULL DEFAULT 0,
			status INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS group_members (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			group_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			role VARCHAR(32) NOT NULL DEFAULT 'member',
			joined_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(group_id, user_id),
			FOREIGN KEY (group_id) REFERENCES poll_groups(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS group_polls (
			group_id INTEGER NOT NULL,
			poll_id INTEGER NOT NULL,
			PRIMARY KEY(group_id, poll_id),
			FOREIGN KEY (group_id) REFERENCES poll_groups(id) ON DELETE CASCADE,
			FOREIGN KEY (poll_id) REFERENCES polls(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS search_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL DEFAULT 0,
			keyword VARCHAR(128) NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS poll_templates (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			name VARCHAR(128) NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			category VARCHAR(64) NOT NULL DEFAULT '',
			content TEXT NOT NULL,
			is_public INTEGER NOT NULL DEFAULT 1,
			use_count INTEGER NOT NULL DEFAULT 0,
			status INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS share_links (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			poll_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			code VARCHAR(16) NOT NULL UNIQUE,
			max_uses INTEGER NOT NULL DEFAULT 100,
			used_count INTEGER NOT NULL DEFAULT 0,
			expires_at DATETIME,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (poll_id) REFERENCES polls(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS share_activities (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			share_id INTEGER NOT NULL,
			ip_address VARCHAR(64) NOT NULL DEFAULT '',
			user_agent VARCHAR(512) NOT NULL DEFAULT '',
			user_id INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (share_id) REFERENCES share_links(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS export_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			poll_id INTEGER NOT NULL,
			format VARCHAR(16) NOT NULL DEFAULT 'csv',
			status INTEGER NOT NULL DEFAULT 1,
			file_path VARCHAR(512) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS user_activities (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			action VARCHAR(64) NOT NULL,
			target_id INTEGER NOT NULL DEFAULT 0,
			detail TEXT NOT NULL DEFAULT '',
			ip_address VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS blacklist (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			target_id INTEGER NOT NULL,
			reason VARCHAR(256) NOT NULL DEFAULT '',
			type VARCHAR(32) NOT NULL DEFAULT 'user',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(user_id, target_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_polls_user_id ON polls(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_polls_status ON polls(status)`,
		`CREATE INDEX IF NOT EXISTS idx_votes_poll_id ON votes(poll_id)`,
		`CREATE INDEX IF NOT EXISTS idx_votes_user_id ON votes(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_comments_poll_id ON comments(poll_id)`,
		`CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs(user_id)`,
	}

	for i, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return fmt.Errorf("迁移 %d 失败: %w", i+1, err)
		}
	}
	log.Println("数据库迁移完成")

	salt := "voting-system-salt-2024"
	hash := hashPassword("admin123", salt)
	_, err := db.Exec(`INSERT OR IGNORE INTO users (username, password, nickname, email, role, status) VALUES ('admin', ?, '系统管理员', 'admin@voting.com', 'admin', 1)`, hash)
	if err != nil {
		return fmt.Errorf("种子数据失败: %w", err)
	}

	tagNames := []string{"社会", "科技", "娱乐", "体育", "教育", "政治", "生活", "文化", "经济", "健康"}
	for _, name := range tagNames {
		db.Exec(`INSERT OR IGNORE INTO tags (name) VALUES (?)`, name)
	}

	log.Println("种子数据初始化完成")
	return nil
}

func hashPassword(password, salt string) string {
	h := sha256.New()
	h.Write([]byte(password))
	h.Write([]byte(salt))
	return hex.EncodeToString(h.Sum(nil))
}
