package vfs

import (
	"database/sql"
	"fmt"
	"path"
	"strings"
	"time"
)

// ==================== 目录操作 ====================

// Mkdir 创建目录
func (vfs *VFS) Mkdir(dirPath string, user *User, group *Group, perm int) error {
	if user == nil {
		return fmt.Errorf("authentication required")
	}

	Info("Creating directory: %s (perm=%03d)", dirPath, perm)
	
	dirPath = path.Clean(dirPath)
	if dirPath == "/" {
		return fmt.Errorf("root directory already exists")
	}

	// 检查父目录是否存在
	parentPath := path.Dir(dirPath)
	parent, err := vfs.ResolvePath(parentPath)
	if err != nil {
		return fmt.Errorf("parent directory not found: %w", err)
	}
	if !parent.IsDir {
		return fmt.Errorf("parent is not a directory")
	}
	Debug("Parent directory: id=%d, name=%s, level=%d", parent.ID, parent.Name, parent.Level)

	// 检查是否有父目录的写权限
	checker := NewPermissionChecker(user, group)
	if !checker.CheckWrite(parent) {
		return fmt.Errorf("permission denied")
	}
	Debug("Write permission check passed")

	// 检查目录层级（最多4级）
	if parent.Level >= 3 {
		return fmt.Errorf("maximum directory depth (4 levels) exceeded")
	}
	Debug("Level check passed: new level will be %d", parent.Level+1)

	// 检查目录是否已存在
	dirName := path.Base(dirPath)
	_, err = vfs.getFileByNameAndParent(dirName, parent.ID)
	if err == nil {
		return fmt.Errorf("directory already exists: %s", dirPath)
	}

	// 创建目录
	_, err = vfs.db.GetDB().Exec(
		"INSERT INTO files (name, parent_id, is_dir, owner_id, group_id, permissions, level, content) VALUES (?, ?, 1, ?, ?, ?, ?, '')",
		dirName, parent.ID, user.ID, group.ID, perm, parent.Level+1,
	)
	if err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	Info("Directory created: %s", dirPath)
	return nil
}

// ListDir 列出目录内容
func (vfs *VFS) ListDir(dirPath string, user *User, group *Group) ([]*FileInfo, error) {
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	dirPath = path.Clean(dirPath)
	dir, err := vfs.ResolvePath(dirPath)
	if err != nil {
		return nil, err
	}
	if !dir.IsDir {
		return nil, fmt.Errorf("not a directory: %s", dirPath)
	}

	// 检查是否有目录的读和执行权限
	checker := NewPermissionChecker(user, group)
	if !checker.CheckRead(dir) || !checker.CheckExecute(dir) {
		return nil, fmt.Errorf("permission denied")
	}

	rows, err := vfs.db.GetDB().Query(
		`SELECT f.id, f.name, f.is_dir, LENGTH(f.content), u.username, g.name, f.permissions, f.level, f.updated_at 
		 FROM files f
		 LEFT JOIN users u ON f.owner_id = u.id
		 LEFT JOIN groups g ON f.group_id = g.id
		 WHERE f.parent_id = ?
		 ORDER BY f.is_dir DESC, f.name`,
		dir.ID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*FileInfo
	for rows.Next() {
		var info FileInfo
		var isDir int
		if err := rows.Scan(&info.ID, &info.Name, &isDir, &info.Size, &info.Owner, &info.Group, &info.Permissions, &info.Level, &info.UpdatedAt); err != nil {
			return nil, err
		}
		info.IsDir = isDir != 0
		files = append(files, &info)
	}

	return files, nil
}

// ==================== 文件操作 ====================

// CreateFile 创建文件
func (vfs *VFS) CreateFile(filePath string, content string, user *User, group *Group, perm int) error {
	if user == nil {
		return fmt.Errorf("authentication required")
	}

	Info("Creating file: %s (size=%d, perm=%03d)", filePath, len(content), perm)
	
	filePath = path.Clean(filePath)
	if filePath == "/" {
		return fmt.Errorf("cannot create file at root")
	}

	// 检查父目录
	parentPath := path.Dir(filePath)
	parent, err := vfs.ResolvePath(parentPath)
	if err != nil {
		return fmt.Errorf("parent directory not found: %w", err)
	}
	if !parent.IsDir {
		return fmt.Errorf("parent is not a directory")
	}
	Debug("Parent directory: id=%d, name=%s", parent.ID, parent.Name)

	// 检查是否有父目录的写权限
	checker := NewPermissionChecker(user, group)
	if !checker.CheckWrite(parent) {
		return fmt.Errorf("permission denied")
	}

	// 检查文件层级
	if parent.Level >= 3 {
		return fmt.Errorf("cannot create file at this level")
	}

	fileName := path.Base(filePath)

	// 检查文件是否已存在
	existing, err := vfs.getFileByNameAndParent(fileName, parent.ID)
	if err == nil {
		// 文件已存在，检查是否有写权限
		if !checker.CheckWrite(existing) {
			return fmt.Errorf("permission denied")
		}
		// 更新文件
		_, err = vfs.db.GetDB().Exec(
			"UPDATE files SET content = ?, updated_at = ? WHERE id = ?",
			content, time.Now(), existing.ID,
		)
		if err != nil {
			return fmt.Errorf("failed to update file: %w", err)
		}
		Info("File updated: %s", filePath)
		return nil
	}

	// 创建新文件
	_, err = vfs.db.GetDB().Exec(
		"INSERT INTO files (name, parent_id, is_dir, owner_id, group_id, permissions, level, content) VALUES (?, ?, 0, ?, ?, ?, ?, ?)",
		fileName, parent.ID, user.ID, group.ID, perm, parent.Level+1, content,
	)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	Info("File created: %s", filePath)
	return nil
}

// ReadFile 读取文件内容
func (vfs *VFS) ReadFile(filePath string, user *User, group *Group) (string, error) {
	if user == nil {
		return "", fmt.Errorf("authentication required")
	}

	Debug("Reading file: %s", filePath)
	
	filePath = path.Clean(filePath)
	file, err := vfs.ResolvePath(filePath)
	if err != nil {
		return "", err
	}
	if file.IsDir {
		return "", fmt.Errorf("cannot read directory as file: %s", filePath)
	}

	// 检查读权限
	checker := NewPermissionChecker(user, group)
	if !checker.CheckRead(file) {
		Debug("Read permission denied for file: %s", filePath)
		return "", fmt.Errorf("permission denied")
	}

	Info("File read: %s (size=%d)", filePath, len(file.Content))
	return file.Content, nil
}

// Delete 删除文件或目录
func (vfs *VFS) Delete(filePath string, user *User, group *Group, recursive bool) error {
	if user == nil {
		return fmt.Errorf("authentication required")
	}

	Info("Deleting: %s (recursive=%v)", filePath, recursive)
	
	filePath = path.Clean(filePath)
	if filePath == "/" {
		return fmt.Errorf("cannot delete root directory")
	}

	file, err := vfs.ResolvePath(filePath)
	if err != nil {
		return err
	}

	// 检查是否有父目录的写权限
	parent, err := vfs.GetFileByID(*file.ParentID)
	if err != nil {
		return err
	}

	checker := NewPermissionChecker(user, group)
	if !checker.CheckWrite(parent) {
		Debug("Delete permission denied for parent of: %s", filePath)
		return fmt.Errorf("permission denied")
	}

	// 如果是目录，检查是否为空（除非递归删除）
	if file.IsDir {
		var count int
		err := vfs.db.GetDB().QueryRow(
			"SELECT COUNT(*) FROM files WHERE parent_id = ?",
			file.ID,
		).Scan(&count)
		if err != nil {
			return err
		}
		Debug("Directory contains %d items", count)
		if count > 0 && !recursive {
			return fmt.Errorf("directory not empty, use -r to remove recursively")
		}
	}

	// 删除文件/目录（级联删除由外键约束处理）
	_, err = vfs.db.GetDB().Exec("DELETE FROM files WHERE id = ?", file.ID)
	if err != nil {
		return fmt.Errorf("failed to delete: %w", err)
	}

	Info("Deleted: %s", filePath)
	return err
}

// Move 移动或重命名文件/目录
func (vfs *VFS) Move(srcPath, dstPath string, user *User, group *Group) error {
	if user == nil {
		return fmt.Errorf("authentication required")
	}

	Info("Moving: %s -> %s", srcPath, dstPath)
	
	srcPath = path.Clean(srcPath)
	dstPath = path.Clean(dstPath)

	if srcPath == "/" {
		return fmt.Errorf("cannot move root directory")
	}

	src, err := vfs.ResolvePath(srcPath)
	if err != nil {
		return err
	}

	// 检查源文件的写权限（父目录）
	checker := NewPermissionChecker(user, group)
	srcParent, err := vfs.GetFileByID(*src.ParentID)
	if err != nil {
		return err
	}
	if !checker.CheckWrite(srcParent) {
		Debug("Move permission denied for source: %s", srcPath)
		return fmt.Errorf("permission denied for source")
	}

	// 解析目标路径
	dstParentPath := path.Dir(dstPath)
	dstParent, err := vfs.ResolvePath(dstParentPath)
	if err != nil {
		return fmt.Errorf("destination parent not found: %w", err)
	}
	if !dstParent.IsDir {
		return fmt.Errorf("destination parent is not a directory")
	}

	// 检查目标父目录的写权限
	if !checker.CheckWrite(dstParent) {
		Debug("Move permission denied for destination: %s", dstPath)
		return fmt.Errorf("permission denied for destination")
	}

	// 检查目标层级
	if dstParent.Level >= 3 {
		return fmt.Errorf("cannot move to this level (max 4 levels)")
	}

	dstName := path.Base(dstPath)

	// 检查目标是否已存在
	_, err = vfs.getFileByNameAndParent(dstName, dstParent.ID)
	if err == nil {
		return fmt.Errorf("destination already exists: %s", dstPath)
	}

	// 更新文件
	_, err = vfs.db.GetDB().Exec(
		"UPDATE files SET name = ?, parent_id = ?, level = ?, updated_at = ? WHERE id = ?",
		dstName, dstParent.ID, dstParent.Level+1, time.Now(), src.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to move file: %w", err)
	}

	// 如果是目录，需要更新所有子项的 level
	if src.IsDir {
		levelDiff := dstParent.Level + 1 - src.Level
		if levelDiff != 0 {
			Debug("Updating children levels by %d", levelDiff)
			_, err = vfs.updateChildrenLevel(src.ID, levelDiff)
			if err != nil {
				return fmt.Errorf("failed to update children levels: %w", err)
			}
		}
	}

	Info("Moved: %s -> %s", srcPath, dstPath)
	return nil
}

// updateChildrenLevel 递归更新子项的 level
func (vfs *VFS) updateChildrenLevel(parentID int64, levelDiff int) (sql.Result, error) {
	return vfs.db.GetDB().Exec(
		"UPDATE files SET level = level + ? WHERE parent_id = ?",
		levelDiff, parentID,
	)
}

// Chmod 修改权限
func (vfs *VFS) Chmod(filePath string, perm int, user *User, group *Group) error {
	if user == nil {
		return fmt.Errorf("authentication required")
	}

	Info("Changing permissions: %s -> %03d", filePath, perm)
	
	filePath = path.Clean(filePath)
	file, err := vfs.ResolvePath(filePath)
	if err != nil {
		return err
	}

	// 只有 root 或 owner 可以修改权限
	if !user.IsRoot && file.OwnerID != user.ID {
		return fmt.Errorf("permission denied: only root or owner can change permissions")
	}

	_, err = vfs.db.GetDB().Exec(
		"UPDATE files SET permissions = ?, updated_at = ? WHERE id = ?",
		perm, time.Now(), file.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to change permissions: %w", err)
	}

	Info("Permissions changed: %s -> %03d", filePath, perm)
	return nil
}

// Chown 修改所有者
func (vfs *VFS) Chown(filePath string, newOwnerID int64, user *User, group *Group) error {
	if user == nil {
		return fmt.Errorf("authentication required")
	}

	// 只有 root 可以修改所有者
	if !user.IsRoot {
		return fmt.Errorf("permission denied: only root can change owner")
	}

	filePath = path.Clean(filePath)
	file, err := vfs.ResolvePath(filePath)
	if err != nil {
		return err
	}

	// 验证新用户是否存在
	_, err = vfs.GetUserByID(newOwnerID)
	if err != nil {
		return fmt.Errorf("user not found: %d", newOwnerID)
	}

	_, err = vfs.db.GetDB().Exec(
		"UPDATE files SET owner_id = ?, updated_at = ? WHERE id = ?",
		newOwnerID, time.Now(), file.ID,
	)
	return err
}

// Chgrp 修改所属组
func (vfs *VFS) Chgrp(filePath string, newGroupID int64, user *User, group *Group) error {
	if user == nil {
		return fmt.Errorf("authentication required")
	}

	filePath = path.Clean(filePath)
	file, err := vfs.ResolvePath(filePath)
	if err != nil {
		return err
	}

	// 只有 root 或 owner 可以修改组
	if !user.IsRoot && file.OwnerID != user.ID {
		return fmt.Errorf("permission denied: only root or owner can change group")
	}

	// 验证新组是否存在
	_, err = vfs.GetGroupByID(newGroupID)
	if err != nil {
		return fmt.Errorf("group not found: %d", newGroupID)
	}

	_, err = vfs.db.GetDB().Exec(
		"UPDATE files SET group_id = ?, updated_at = ? WHERE id = ?",
		newGroupID, time.Now(), file.ID,
	)
	return err
}

// ==================== 内容查询 ====================

// SearchContent 搜索文件内容
func (vfs *VFS) SearchContent(keyword string, user *User, group *Group) ([]*FileInfo, error) {
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	Info("Searching content for: %s", keyword)
	
	checker := NewPermissionChecker(user, group)
	start := time.Now()

	rows, err := vfs.db.GetDB().Query(
		`SELECT f.id, f.name, f.is_dir, LENGTH(f.content), u.username, g.name, f.permissions, f.level, f.updated_at 
		 FROM files f
		 LEFT JOIN users u ON f.owner_id = u.id
		 LEFT JOIN groups g ON f.group_id = g.id
		 WHERE f.is_dir = 0 AND f.content LIKE ?`,
		"%"+keyword+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*FileInfo
	for rows.Next() {
		var info FileInfo
		var isDir int
		if err := rows.Scan(&info.ID, &info.Name, &isDir, &info.Size, &info.Owner, &info.Group, &info.Permissions, &info.Level, &info.UpdatedAt); err != nil {
			return nil, err
		}
		info.IsDir = isDir != 0

		// 检查读权限
		file, err := vfs.GetFileByID(info.ID)
		if err != nil {
			continue
		}
		if !checker.CheckRead(file) {
			DDebug("Skipping file %s (permission denied)", info.Name)
			continue
		}

		files = append(files, &info)
	}

	Info("Search completed in %v, found %d files", time.Since(start), len(files))
	return files, nil
}

// FindByName 按名称搜索文件
func (vfs *VFS) FindByName(pattern string, user *User, group *Group) ([]*FileInfo, error) {
	if user == nil {
		return nil, fmt.Errorf("authentication required")
	}

	checker := NewPermissionChecker(user, group)

	rows, err := vfs.db.GetDB().Query(
		`SELECT f.id, f.name, f.is_dir, LENGTH(f.content), u.username, g.name, f.permissions, f.level, f.updated_at 
		 FROM files f
		 LEFT JOIN users u ON f.owner_id = u.id
		 LEFT JOIN groups g ON f.group_id = g.id
		 WHERE f.name LIKE ?`,
		"%"+pattern+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*FileInfo
	for rows.Next() {
		var info FileInfo
		var isDir int
		if err := rows.Scan(&info.ID, &info.Name, &isDir, &info.Size, &info.Owner, &info.Group, &info.Permissions, &info.Level, &info.UpdatedAt); err != nil {
			return nil, err
		}
		info.IsDir = isDir != 0

		// 检查读权限
		file, err := vfs.GetFileByID(info.ID)
		if err != nil {
			continue
		}
		if !checker.CheckRead(file) {
			continue
		}

		files = append(files, &info)
	}

	return files, nil
}

// GetTree 获取目录树
func (vfs *VFS) GetTree(dirPath string, user *User, group *Group) (string, error) {
	if user == nil {
		return "", fmt.Errorf("authentication required")
	}

	dirPath = path.Clean(dirPath)
	dir, err := vfs.ResolvePath(dirPath)
	if err != nil {
		return "", err
	}
	if !dir.IsDir {
		return "", fmt.Errorf("not a directory: %s", dirPath)
	}

	checker := NewPermissionChecker(user, group)
	if !checker.CheckExecute(dir) {
		return "", fmt.Errorf("permission denied")
	}

	var builder strings.Builder
	vfs.printTree(dir, "", true, checker, &builder)
	return builder.String(), nil
}

func (vfs *VFS) printTree(dir *File, prefix string, isLast bool, checker *PermissionChecker, builder *strings.Builder) {
	// 添加当前目录/文件到树
	fullPath, _ := vfs.GetFullPath(dir)
	name := fullPath
	if name == "/" {
		name = "/"
	} else {
		name = dir.Name
	}

	if isLast {
		builder.WriteString(prefix + "└── " + name + "\n")
	} else {
		builder.WriteString(prefix + "├── " + name + "\n")
	}

	if !dir.IsDir {
		return
	}

	// 获取子项
	rows, err := vfs.db.GetDB().Query(
		"SELECT id, name, is_dir, owner_id, group_id, permissions FROM files WHERE parent_id = ? ORDER BY is_dir DESC, name",
		dir.ID,
	)
	if err != nil {
		return
	}
	defer rows.Close()

	var children []*File
	for rows.Next() {
		var f File
		var isDirInt int
		if err := rows.Scan(&f.ID, &f.Name, &isDirInt, &f.OwnerID, &f.GroupID, &f.Permissions); err != nil {
			continue
		}
		f.IsDir = isDirInt != 0
		// 检查是否有执行权限
		if checker.CheckExecute(&f) {
			children = append(children, &f)
		}
	}

	// 递归打印子项
	newPrefix := prefix
	if isLast {
		newPrefix += "    "
	} else {
		newPrefix += "│   "
	}

	for i, child := range children {
		// 获取完整信息
		childFile, _ := vfs.GetFileByID(child.ID)
		if childFile != nil {
			vfs.printTree(childFile, newPrefix, i == len(children)-1, checker, builder)
		}
	}
}

// InitRoot 初始化根目录
func (vfs *VFS) InitRoot(rootUser *User, rootGroup *Group) error {
	// 检查根目录是否已存在
	_, err := vfs.getRoot()
	if err == nil {
		return nil // 根目录已存在
	}

	// 创建根目录
	_, err = vfs.db.GetDB().Exec(
		"INSERT INTO files (name, parent_id, is_dir, owner_id, group_id, permissions, level) VALUES ('', NULL, 1, ?, ?, ?, 0)",
		rootUser.ID, rootGroup.ID, 755,
	)
	return err
}
