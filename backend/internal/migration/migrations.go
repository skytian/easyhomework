package migration

// getMigrations returns all database migrations in order
func getMigrations() []Migration {
	return []Migration{
		{
			Version:     "001_create_families_table",
			Description: "Create families table",
			Up: `
				CREATE TABLE IF NOT EXISTS families (
					id CHAR(36) PRIMARY KEY,
					name VARCHAR(100) NOT NULL,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
			`,
			Down: "DROP TABLE IF EXISTS families;",
		},
		{
			Version:     "002_create_users_table",
			Description: "Create users table",
			Up: `
				CREATE TABLE IF NOT EXISTS users (
					id CHAR(36) PRIMARY KEY,
					phone VARCHAR(20) UNIQUE NOT NULL,
					name VARCHAR(100) NOT NULL,
					role ENUM('parent', 'child', 'grandparent') NOT NULL,
					family_id CHAR(36),
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
					INDEX idx_users_family_id (family_id),
					INDEX idx_users_phone (phone),
					INDEX idx_users_role (role),
					FOREIGN KEY (family_id) REFERENCES families(id) ON DELETE CASCADE
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
			`,
			Down: "DROP TABLE IF EXISTS users;",
		},
		{
			Version:     "003_create_homework_table",
			Description: "Create homework table",
			Up: `
				CREATE TABLE IF NOT EXISTS homework (
					id CHAR(36) PRIMARY KEY,
					title VARCHAR(200) NOT NULL,
					description TEXT NOT NULL,
					subject VARCHAR(50) NOT NULL,
					status ENUM('pending', 'submitted', 'reviewed') DEFAULT 'pending',
					due_date TIMESTAMP NOT NULL,
					family_id CHAR(36) NOT NULL,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
					INDEX idx_homework_family_id (family_id),
					INDEX idx_homework_due_date (due_date),
					INDEX idx_homework_status (status),
					INDEX idx_homework_subject (subject),
					INDEX idx_homework_created_at (created_at DESC),
					FOREIGN KEY (family_id) REFERENCES families(id) ON DELETE CASCADE
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
			`,
			Down: "DROP TABLE IF EXISTS homework;",
		},
		{
			Version:     "004_create_submissions_table",
			Description: "Create submissions table",
			Up: `
				CREATE TABLE IF NOT EXISTS submissions (
					id CHAR(36) PRIMARY KEY,
					homework_id CHAR(36) NOT NULL,
					user_id CHAR(36) NOT NULL,
					status VARCHAR(50) NOT NULL,
					submitted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
					INDEX idx_submissions_homework_id (homework_id),
					INDEX idx_submissions_user_id (user_id),
					INDEX idx_submissions_submitted_at (submitted_at DESC),
					UNIQUE KEY unique_homework_user (homework_id, user_id),
					FOREIGN KEY (homework_id) REFERENCES homework(id) ON DELETE CASCADE,
					FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
			`,
			Down: "DROP TABLE IF EXISTS submissions;",
		},
		{
			Version:     "005_create_file_attachments_table",
			Description: "Create file_attachments table",
			Up: `
				CREATE TABLE IF NOT EXISTS file_attachments (
					id CHAR(36) PRIMARY KEY,
					submission_id CHAR(36) NOT NULL,
					filename VARCHAR(255) NOT NULL,
					file_url TEXT NOT NULL,
					file_type VARCHAR(50) NOT NULL,
					file_size INTEGER NOT NULL,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					INDEX idx_file_attachments_submission_id (submission_id),
					FOREIGN KEY (submission_id) REFERENCES submissions(id) ON DELETE CASCADE
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
			`,
			Down: "DROP TABLE IF EXISTS file_attachments;",
		},
		{
			Version:     "006_create_reviews_table",
			Description: "Create reviews table",
			Up: `
				CREATE TABLE IF NOT EXISTS reviews (
					id CHAR(36) PRIMARY KEY,
					homework_id CHAR(36) NOT NULL,
					user_id CHAR(36) NOT NULL,
					score INTEGER CHECK (score >= 1 AND score <= 5),
					comment TEXT,
					encouragement TEXT,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
					INDEX idx_reviews_homework_id (homework_id),
					INDEX idx_reviews_user_id (user_id),
					INDEX idx_reviews_created_at (created_at DESC),
					UNIQUE KEY unique_homework_reviewer (homework_id, user_id),
					FOREIGN KEY (homework_id) REFERENCES homework(id) ON DELETE CASCADE,
					FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
			`,
			Down: "DROP TABLE IF EXISTS reviews;",
		},
		{
			Version:     "007_insert_test_families",
			Description: "Insert test families",
			Up:          `INSERT IGNORE INTO families (id, name) VALUES ('550e8400-e29b-41d4-a716-446655440000', '张家'), ('550e8400-e29b-41d4-a716-446655440010', '李家')`,
			Down:        `DELETE FROM families WHERE id IN ('550e8400-e29b-41d4-a716-446655440000', '550e8400-e29b-41d4-a716-446655440010')`,
		},
		{
			Version:     "008_insert_test_users",
			Description: "Insert test users",
			Up: `INSERT IGNORE INTO users (id, phone, name, role, family_id) VALUES 
				('550e8400-e29b-41d4-a716-446655440001', '13800138000', '张爸爸', 'parent', '550e8400-e29b-41d4-a716-446655440000'),
				('550e8400-e29b-41d4-a716-446655440002', '13800138001', '小明', 'child', '550e8400-e29b-41d4-a716-446655440000'),
				('550e8400-e29b-41d4-a716-446655440003', '13800138002', '张奶奶', 'grandparent', '550e8400-e29b-41d4-a716-446655440000'),
				('550e8400-e29b-41d4-a716-446655440011', '13800138010', '李妈妈', 'parent', '550e8400-e29b-41d4-a716-446655440010'),
				('550e8400-e29b-41d4-a716-446655440012', '13800138011', '小红', 'child', '550e8400-e29b-41d4-a716-446655440010')`,
			Down: `DELETE FROM users WHERE id IN ('550e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440011', '550e8400-e29b-41d4-a716-446655440012')`,
		},
		{
			Version:     "009_insert_test_homework",
			Description: "Insert test homework",
			Up: `INSERT IGNORE INTO homework (id, title, description, subject, status, due_date, family_id) VALUES 
				('660e8400-e29b-41d4-a716-446655440001', '数学练习题', '完成课本第三章的所有练习题，注意计算步骤', '数学', 'pending', '2024-12-25 18:00:00', '550e8400-e29b-41d4-a716-446655440000'),
				('660e8400-e29b-41d4-a716-446655440002', '英语单词背诵', '背诵Unit 5的所有单词，准备明天听写', '英语', 'submitted', '2024-12-24 20:00:00', '550e8400-e29b-41d4-a716-446655440000'),
				('660e8400-e29b-41d4-a716-446655440003', '语文作文', '写一篇关于春节的作文，不少于300字', '语文', 'reviewed', '2024-12-23 17:00:00', '550e8400-e29b-41d4-a716-446655440000'),
				('660e8400-e29b-41d4-a716-446655440004', '科学实验报告', '观察植物生长，记录一周的变化', '科学', 'pending', '2024-12-30 16:00:00', '550e8400-e29b-41d4-a716-446655440010')`,
			Down: `DELETE FROM homework WHERE id IN ('660e8400-e29b-41d4-a716-446655440001', '660e8400-e29b-41d4-a716-446655440002', '660e8400-e29b-41d4-a716-446655440003', '660e8400-e29b-41d4-a716-446655440004')`,
		},
		{
			Version:     "010_insert_test_submissions",
			Description: "Insert test submissions",
			Up: `INSERT IGNORE INTO submissions (id, homework_id, user_id, status, submitted_at) VALUES 
				('770e8400-e29b-41d4-a716-446655440001', '660e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440002', '已完全完成', '2024-12-24 15:30:00'),
				('770e8400-e29b-41d4-a716-446655440002', '660e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440002', '基本完成', '2024-12-23 14:20:00')`,
			Down: `DELETE FROM submissions WHERE id IN ('770e8400-e29b-41d4-a716-446655440001', '770e8400-e29b-41d4-a716-446655440002')`,
		},
		{
			Version:     "011_insert_test_reviews",
			Description: "Insert test reviews",
			Up:          `INSERT IGNORE INTO reviews (id, homework_id, user_id, score, comment, encouragement) VALUES ('880e8400-e29b-41d4-a716-446655440001', '660e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440001', 4, '作文写得很好，语言流畅，内容丰富。注意个别字的书写。', '继续保持，你的写作能力在不断提高！')`,
			Down:        `DELETE FROM reviews WHERE id = '880e8400-e29b-41d4-a716-446655440001'`,
		},
	}
}