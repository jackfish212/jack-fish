package vfs

import (
	"time"
)

// User 用户模型
type User struct {
	ID        int64     `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	APIKey    string    `json:"api_key" db:"api_key"`
	IsRoot    bool      `json:"is_root" db:"is_root"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Group 用户组模型
type Group struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// UserGroup 用户-组关联
type UserGroup struct {
	UserID  int64 `json:"user_id" db:"user_id"`
	GroupID int64 `json:"group_id" db:"group_id"`
}

// File 文件/目录模型
type File struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	ParentID    *int64    `json:"parent_id" db:"parent_id"`
	IsDir       bool      `json:"is_dir" db:"is_dir"`
	Content     string    `json:"content,omitempty" db:"content"`
	OwnerID     int64     `json:"owner_id" db:"owner_id"`
	GroupID     int64     `json:"group_id" db:"group_id"`
	Permissions int       `json:"permissions" db:"permissions"`
	Level       int       `json:"level" db:"level"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// FileInfo 文件信息（用于列表显示）
type FileInfo struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	IsDir       bool      `json:"is_dir"`
	Size        int       `json:"size"`
	Owner       string    `json:"owner"`
	Group       string    `json:"group"`
	Permissions int       `json:"permissions"`
	Level       int       `json:"level"`
	UpdatedAt   time.Time `json:"updated_at"`
}
