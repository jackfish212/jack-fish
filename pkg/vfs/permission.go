package vfs

import (
	"fmt"
)

// Permission 权限常量
const (
	PermRead    = 4
	PermWrite   = 2
	PermExecute = 1

	// 默认权限
	DefaultFilePerm  = 644
	DefaultDirPerm   = 755
	DefaultRootPerm  = 777
)

// PermissionChecker 权限检查器
type PermissionChecker struct {
	user  *User
	group *Group
}

// NewPermissionChecker 创建权限检查器
func NewPermissionChecker(user *User, group *Group) *PermissionChecker {
	return &PermissionChecker{
		user:  user,
		group: group,
	}
}

// CheckPermission 检查是否有指定权限
// permType: 'r', 'w', 'x'
func (pc *PermissionChecker) CheckPermission(file *File, permType rune) bool {
	// root 用户有所有权限
	if pc.user != nil && pc.user.IsRoot {
		return true
	}

	var requiredPerm int
	switch permType {
	case 'r':
		requiredPerm = PermRead
	case 'w':
		requiredPerm = PermWrite
	case 'x':
		requiredPerm = PermExecute
	default:
		return false
	}

	permissions := file.Permissions

	// 检查是否是 owner
	if pc.user != nil && file.OwnerID == pc.user.ID {
		return (permissions/100)%10 >= requiredPerm
	}

	// 检查是否是 group 成员
	if pc.user != nil && pc.group != nil && file.GroupID == pc.group.ID {
		return (permissions/10)%10 >= requiredPerm
	}

	// 其他用户
	return permissions%10 >= requiredPerm
}

// CheckRead 检查读权限
func (pc *PermissionChecker) CheckRead(file *File) bool {
	return pc.CheckPermission(file, 'r')
}

// CheckWrite 检查写权限
func (pc *PermissionChecker) CheckWrite(file *File) bool {
	return pc.CheckPermission(file, 'w')
}

// CheckExecute 检查执行权限（目录的进入权限）
func (pc *PermissionChecker) CheckExecute(file *File) bool {
	return pc.CheckPermission(file, 'x')
}

// ParsePermission 解析权限字符串（如 "755"）为整数
func ParsePermission(perm string) (int, error) {
	if len(perm) != 3 {
		return 0, fmt.Errorf("invalid permission format, expected 3 digits like '755'")
	}

	var result int
	for i, c := range perm {
		if c < '0' || c > '7' {
			return 0, fmt.Errorf("invalid permission digit: %c", c)
		}
		val := int(c - '0')
		for j := 0; j < 2-i; j++ {
			val *= 10
		}
		result += val
	}
	return result, nil
}

// FormatPermission 格式化权限为字符串
func FormatPermission(perm int) string {
	return fmt.Sprintf("%03d", perm)
}

// GetPermissionString 获取权限的字符表示（如 rwxr-xr-x）
func GetPermissionString(perm int, isDir bool) string {
	result := ""
	if isDir {
		result = "d"
	} else {
		result = "-"
	}

	owner := (perm / 100) % 10
	group := (perm / 10) % 10
	other := perm % 10

	result += permBits(owner)
	result += permBits(group)
	result += permBits(other)

	return result
}

func permBits(p int) string {
	result := ""
	if p&PermRead != 0 {
		result += "r"
	} else {
		result += "-"
	}
	if p&PermWrite != 0 {
		result += "w"
	} else {
		result += "-"
	}
	if p&PermExecute != 0 {
		result += "x"
	} else {
		result += "-"
	}
	return result
}
