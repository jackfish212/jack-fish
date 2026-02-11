package vfs

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"
)

// LogLevel 日志级别
type LogLevel int

const (
	// LogLevelError 错误级别 (默认)
	LogLevelError LogLevel = iota
	// LogLevelInfo INFO级别 (-v)
	LogLevelInfo
	// LogLevelDebug DEBUG级别 (-vv)
	LogLevelDebug
	// LogLevelDDebug DDEBUG级别 (-vvv)
	LogLevelDDebug
)

var (
	// 全局日志级别
	globalLogLevel = LogLevelError
	// 当前操作用户
	currentUser     *User
	currentUserLock sync.RWMutex
	// 日志前缀
	levelNames = map[LogLevel]string{
		LogLevelError:  "ERROR",
		LogLevelInfo:   "INFO",
		LogLevelDebug:  "DEBUG",
		LogLevelDDebug: "DDEBUG",
	}
)

// SetCurrentUser 设置当前操作用户
func SetCurrentUser(user *User) {
	currentUserLock.Lock()
	defer currentUserLock.Unlock()
	currentUser = user
}

// GetCurrentUser 获取当前操作用户
func GetCurrentUser() *User {
	currentUserLock.RLock()
	defer currentUserLock.RUnlock()
	return currentUser
}

// getCurrentUserInfo 获取当前用户信息字符串
func getCurrentUserInfo() string {
	currentUserLock.RLock()
	defer currentUserLock.RUnlock()
	if currentUser == nil {
		return "anonymous"
	}
	return currentUser.Username
}

// SetLogLevel 设置全局日志级别
func SetLogLevel(level LogLevel) {
	globalLogLevel = level
}

// SetLogLevelFromCount 根据 -v 参数数量设置日志级别
func SetLogLevelFromCount(count int) {
	switch count {
	case 0:
		SetLogLevel(LogLevelError)
	case 1:
		SetLogLevel(LogLevelInfo)
	case 2:
		SetLogLevel(LogLevelDebug)
	default:
		SetLogLevel(LogLevelDDebug)
	}
}

// GetLogLevel 获取当前日志级别
func GetLogLevel() LogLevel {
	return globalLogLevel
}

// Logger 日志记录器
type Logger struct {
	prefix string
}

// NewLogger 创建新的日志记录器
func NewLogger(prefix string) *Logger {
	return &Logger{prefix: prefix}
}

// log 内部日志输出方法
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if globalLogLevel < level {
		return
	}

	levelName := levelNames[level]
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	userInfo := getCurrentUserInfo()
	
	var msg string
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	} else {
		msg = format
	}

	if l.prefix != "" {
		log.Printf("[%s] [%s] %s [%s] %s", timestamp, userInfo, levelName, l.prefix, msg)
	} else {
		log.Printf("[%s] [%s] %s %s", timestamp, userInfo, levelName, msg)
	}
}

// Error 错误日志
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(LogLevelError, format, args...)
}

// Info INFO级别日志 (-v)
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(LogLevelInfo, format, args...)
}

// Debug DEBUG级别日志 (-vv)
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(LogLevelDebug, format, args...)
}

// DDebug DDEBUG级别日志 (-vvv)
func (l *Logger) DDebug(format string, args ...interface{}) {
	l.log(LogLevelDDebug, format, args...)
}

// ============ 全局日志函数 ============

// Error 全局错误日志
func Error(format string, args ...interface{}) {
	NewLogger("").Error(format, args...)
}

// Info 全局INFO日志 (-v)
func Info(format string, args ...interface{}) {
	NewLogger("").Info(format, args...)
}

// Debug 全局DEBUG日志 (-vv)
func Debug(format string, args ...interface{}) {
	NewLogger("").Debug(format, args...)
}

// DDebug 全局DDEBUG日志 (-vvv)
func DDebug(format string, args ...interface{}) {
	NewLogger("").DDebug(format, args...)
}

// InitLogger 初始化日志系统
func InitLogger() {
	// 设置日志输出格式
	log.SetFlags(0) // 禁用默认格式，我们使用自定义格式
	log.SetOutput(os.Stderr)
}

// StringToLogLevel 字符串转日志级别
func StringToLogLevel(s string) LogLevel {
	s = strings.ToUpper(s)
	switch s {
	case "INFO":
		return LogLevelInfo
	case "DEBUG":
		return LogLevelDebug
	case "DDEBUG":
		return LogLevelDDebug
	default:
		return LogLevelError
	}
}
