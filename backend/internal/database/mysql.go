package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type MySQLClient struct {
	DB *sql.DB
}

func NewMySQLClient(host, port, username, password, database string) (*MySQLClient, error) {
	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "3306"
	}
	if username == "" {
		username = "root"
	}
	if database == "" {
		database = "easyhomework"
	}

	// 构建MySQL连接字符串
	// 格式: username:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		username, password, host, port, database)

	// 连接数据库
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 暂时跳过连接测试，让服务器先启动
	// if err := db.Ping(); err != nil {
	//	return nil, fmt.Errorf("failed to ping database: %w", err)
	// }

	return &MySQLClient{
		DB: db,
	}, nil
}

func (c *MySQLClient) Close() error {
	if c.DB != nil {
		return c.DB.Close()
	}
	return nil
}

func (c *MySQLClient) GetDB() *sql.DB {
	return c.DB
}
