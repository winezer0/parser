package gofulldemo

import (
	"fmt"
	"os"
	"time"

	alias_http "net/http"
)

// 包级变量声明
var GlobalVersion = "1.0.0"

// 包级带类型变量
var MaxItems int = 100

// 包级常量
const AppName = "gofulldemo"

// 常量块
const (
	StatusOK       = 200
	StatusNotFound = 404
)

// iota 枚举
type Level int

const (
	Debug Level = iota
	Info
	Warn
	Error
)

// 结构体类型定义
type User struct {
	ID        int
	Name      string
	email     string // 私有字段
	CreatedAt time.Time
}

// 嵌入字段
type AdminUser struct {
	User
	Role string
}

// 内嵌指针
type SuperAdmin struct {
	*User
	Permissions []string
}

// 类型别名
type MyInt = int

// Newtype 新类型
type Score int

// 指针类型新类型
type ScorePtr *Score

// 切片类型新类型
type Scores []Score

// 泛型类型
type Container[T any] struct {
	Value T
}

// 接口定义
type Reader interface {
	Read(p []byte) (int, error)
}

// 嵌入接口
type ReadWriter interface {
	Reader
	Write(p []byte) (int, error)
}

// 带泛型的接口
type Comparer[T any] interface {
	Compare(other T) int
}

// 函数类型定义
type HandlerFunc func(w alias_http.ResponseWriter, r *alias_http.Request)

// 私有类型
type internalConfig struct {
	apiKey string
}
