package vfs

import (
	"database/sql"
	"fmt"
	"path"
	"strings"
	"time"
)

// VFS 虚拟文件系统
type VFS struct {
	db *DB
}

// NewVFS 创建新的虚拟文件系统
func NewVFS(dbPath string) (*VFS, error) {
	db, err := NewDB(dbPath)
	if err != nil {
		return nil, err
	}
	return &VFS{db: db}, nil
}

// Close 关闭 VFS
func (vfs *VFS) Close() error {
	return vfs.db.Close()
}

// GetDB 获取数据库连接
func (vfs *VFS) GetDB() *DB {
	return vfs.db
}

// ==================== 用户管理 ====================

// CreateUser 创建用户
func (vfs *VFS) CreateUser(username, apiKey string) (*User, error) {
	Info("Creating user: %s", username)
	
	// 检查是否已存在用户
	var count int
	err := vfs.db.GetDB().QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return nil, err
	}

	// 第一个用户是 root
	isRoot := count == 0
	if isRoot {
		Info("First user, setting as root")
	}

	result, err := vfs.db.GetDB().Exec(
		"INSERT INTO users (username, api_key, is_root) VALUES (?, ?, ?)",
		username, apiKey, isRoot,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	id, _ := result.LastInsertId()
	Info("User created: id=%d, username=%s, isRoot=%v", id, username, isRoot)
	
	return &User{
		ID:        id,
		Username:  username,
		APIKey:    apiKey,
		IsRoot:    isRoot,
		CreatedAt: time.Now(),
	}, nil
}

// GetUserByAPIKey 通过 API Key 获取用户
func (vfs *VFS) GetUserByAPIKey(apiKey string) (*User, error) {
	var user User
	err := vfs.db.GetDB().QueryRow(
		"SELECT id, username, api_key, is_root, created_at FROM users WHERE api_key = ?",
		apiKey,
	).Scan(&user.ID, &user.Username, &user.APIKey, &user.IsRoot, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID 通过 ID 获取用户
func (vfs *VFS) GetUserByID(id int64) (*User, error) {
	var user User
	err := vfs.db.GetDB().QueryRow(
		"SELECT id, username, api_key, is_root, created_at FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Username, &user.APIKey, &user.IsRoot, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ListUsers 列出所有用户
func (vfs *VFS) ListUsers() ([]*User, error) {
	rows, err := vfs.db.GetDB().Query(
		"SELECT id, username, api_key, is_root, created_at FROM users ORDER BY id",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.APIKey, &user.IsRoot, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	return users, nil
}

// ==================== 用户组管理 ====================

// CreateGroup 创建用户组
func (vfs *VFS) CreateGroup(name string) (*Group, error) {
	result, err := vfs.db.GetDB().Exec(
		"INSERT INTO groups (name) VALUES (?)",
		name,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}

	id, _ := result.LastInsertId()
	return &Group{
		ID:        id,
		Name:      name,
		CreatedAt: time.Now(),
	}, nil
}

// GetGroupByID 通过 ID 获取用户组
func (vfs *VFS) GetGroupByID(id int64) (*Group, error) {
	var group Group
	err := vfs.db.GetDB().QueryRow(
		"SELECT id, name, created_at FROM groups WHERE id = ?",
		id,
	).Scan(&group.ID, &group.Name, &group.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &group, nil
}

// GetGroupByName 通过名称获取用户组
func (vfs *VFS) GetGroupByName(name string) (*Group, error) {
	var group Group
	err := vfs.db.GetDB().QueryRow(
		"SELECT id, name, created_at FROM groups WHERE name = ?",
		name,
	).Scan(&group.ID, &group.Name, &group.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &group, nil
}

// ListGroups 列出所有用户组
func (vfs *VFS) ListGroups() ([]*Group, error) {
	rows, err := vfs.db.GetDB().Query(
		"SELECT id, name, created_at FROM groups ORDER BY id",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []*Group
	for rows.Next() {
		var group Group
		if err := rows.Scan(&group.ID, &group.Name, &group.CreatedAt); err != nil {
			return nil, err
		}
		groups = append(groups, &group)
	}
	return groups, nil
}

// AddUserToGroup 添加用户到组
func (vfs *VFS) AddUserToGroup(userID, groupID int64) error {
	_, err := vfs.db.GetDB().Exec(
		"INSERT OR IGNORE INTO user_groups (user_id, group_id) VALUES (?, ?)",
		userID, groupID,
	)
	return err
}

// RemoveUserFromGroup 从组中移除用户
func (vfs *VFS) RemoveUserFromGroup(userID, groupID int64) error {
	_, err := vfs.db.GetDB().Exec(
		"DELETE FROM user_groups WHERE user_id = ? AND group_id = ?",
		userID, groupID,
	)
	return err
}

// GetUserGroups 获取用户的所有组
func (vfs *VFS) GetUserGroups(userID int64) ([]*Group, error) {
	rows, err := vfs.db.GetDB().Query(
		`SELECT g.id, g.name, g.created_at FROM groups g
		 INNER JOIN user_groups ug ON g.id = ug.group_id
		 WHERE ug.user_id = ?`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []*Group
	for rows.Next() {
		var group Group
		if err := rows.Scan(&group.ID, &group.Name, &group.CreatedAt); err != nil {
			return nil, err
		}
		groups = append(groups, &group)
	}
	return groups, nil
}

// ==================== 路径解析 ====================

// ResolvePath 解析路径为文件
func (vfs *VFS) ResolvePath(filePath string) (*File, error) {
	DDebug("Resolving path: %s", filePath)
	
	filePath = path.Clean(filePath)
	if filePath == "/" {
		DDebug("Path is root")
		return vfs.getRoot()
	}

	parts := strings.Split(filePath, "/")
	
	// 从根目录开始
	current, err := vfs.getRoot()
	if err != nil {
		return nil, err
	}

	for i, part := range parts {
		if part == "" {
			continue
		}

		DDebug("Looking for part: %s", part)
		file, err := vfs.getFileByNameAndParent(part, current.ID)
		if err != nil {
			Debug("Path not found: %s", strings.Join(parts[:i+1], "/"))
			return nil, fmt.Errorf("path not found: %s", strings.Join(parts[:i+1], "/"))
		}
		current = file
	}

	DDebug("Path resolved: id=%d, name=%s", current.ID, current.Name)
	return current, nil
}

// getRoot 获取根目录
func (vfs *VFS) getRoot() (*File, error) {
	var file File
	var parentID sql.NullInt64
	err := vfs.db.GetDB().QueryRow(
		"SELECT id, name, parent_id, is_dir, content, owner_id, group_id, permissions, level, created_at, updated_at FROM files WHERE parent_id IS NULL",
	).Scan(&file.ID, &file.Name, &parentID, &file.IsDir, &file.Content, &file.OwnerID, &file.GroupID, &file.Permissions, &file.Level, &file.CreatedAt, &file.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("root directory not found")
		}
		return nil, err
	}
	if parentID.Valid {
		file.ParentID = &parentID.Int64
	}
	return &file, nil
}

// getFileByNameAndParent 通过名称和父目录获取文件
func (vfs *VFS) getFileByNameAndParent(name string, parentID interface{}) (*File, error) {
	var file File
	var parentIDPtr sql.NullInt64
	var query string
	var args []interface{}

	if parentID == nil {
		query = "SELECT id, name, parent_id, is_dir, content, owner_id, group_id, permissions, level, created_at, updated_at FROM files WHERE name = ? AND parent_id IS NULL"
		args = []interface{}{name}
	} else {
		query = "SELECT id, name, parent_id, is_dir, content, owner_id, group_id, permissions, level, created_at, updated_at FROM files WHERE name = ? AND parent_id = ?"
		args = []interface{}{name, parentID}
	}

	err := vfs.db.GetDB().QueryRow(query, args...).Scan(
		&file.ID, &file.Name, &parentIDPtr, &file.IsDir, &file.Content,
		&file.OwnerID, &file.GroupID, &file.Permissions, &file.Level,
		&file.CreatedAt, &file.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if parentIDPtr.Valid {
		file.ParentID = &parentIDPtr.Int64
	}
	return &file, nil
}

// GetFileByID 通过 ID 获取文件
func (vfs *VFS) GetFileByID(id int64) (*File, error) {
	var file File
	var parentID sql.NullInt64
	err := vfs.db.GetDB().QueryRow(
		"SELECT id, name, parent_id, is_dir, content, owner_id, group_id, permissions, level, created_at, updated_at FROM files WHERE id = ?",
		id,
	).Scan(&file.ID, &file.Name, &parentID, &file.IsDir, &file.Content, &file.OwnerID, &file.GroupID, &file.Permissions, &file.Level, &file.CreatedAt, &file.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if parentID.Valid {
		file.ParentID = &parentID.Int64
	}
	return &file, nil
}

// GetFullPath 获取文件的完整路径
func (vfs *VFS) GetFullPath(file *File) (string, error) {
	if file.ParentID == nil {
		return "/", nil
	}

	parts := []string{file.Name}
	currentID := *file.ParentID

	for {
		parent, err := vfs.GetFileByID(currentID)
		if err != nil {
			return "", err
		}
		if parent.ParentID == nil {
			break
		}
		parts = append([]string{parent.Name}, parts...)
		currentID = *parent.ParentID
	}

	return "/" + strings.Join(parts, "/"), nil
}
