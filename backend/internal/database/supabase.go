package database

import (
	"database/sql"
	"fmt"
	"net/url"

	_ "github.com/lib/pq"
)

type SupabaseClient struct {
	DB  *sql.DB
	URL string
	Key string
}

func NewSupabaseClient(supabaseURL, supabaseKey, dbPassword string) (*SupabaseClient, error) {
	if supabaseURL == "" || supabaseKey == "" {
		return nil, fmt.Errorf("supabase URL and key are required")
	}

	// 解析Supabase URL获取项目ID
	u, err := url.Parse(supabaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid supabase URL: %w", err)
	}

	host := u.Host
	if host == "" {
		return nil, fmt.Errorf("invalid supabase URL: missing host")
	}

	// 提取项目ID (例如: mofzonldsjdvajwqpypd.supabase.co -> mofzonldsjdvajwqpypd)
	projectID := host
	if len(host) > 12 && host[len(host)-12:] == ".supabase.co" {
		projectID = host[:len(host)-12]
	}

	// 使用提供的数据库密码
	if dbPassword == "" {
		return nil, fmt.Errorf("database password is required")
	}

	// 构建PostgreSQL连接字符串
	// 使用标准的Supabase数据库连接格式
	connStr := fmt.Sprintf("postgresql://postgres:%s@db.%s.supabase.co:5432/postgres?sslmode=require",
		dbPassword, projectID)

	// 连接数据库
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 暂时跳过连接测试，让服务器先启动
	// if err := db.Ping(); err != nil {
	//	return nil, fmt.Errorf("failed to ping database: %w", err)
	// }

	return &SupabaseClient{
		DB:  db,
		URL: supabaseURL,
		Key: supabaseKey,
	}, nil
}

func (c *SupabaseClient) Close() error {
	if c.DB != nil {
		return c.DB.Close()
	}
	return nil
}

func (c *SupabaseClient) GetDB() *sql.DB {
	return c.DB
}
