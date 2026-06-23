package gofulldemo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"github.com/supabase-community/supabase-go"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// GinRouteDemo Gin 路由注册
func GinRouteDemo(r *gin.Engine) {
	r.GET("/api/users", listUsers)
	r.POST("/api/users", createUser)
	r.PUT("/api/users/:id", updateUser)
	r.DELETE("/api/users/:id", deleteUser)
}

func listUsers(c *gin.Context)   { c.JSON(200, nil) }
func createUser(c *gin.Context)  { c.JSON(201, nil) }
func updateUser(c *gin.Context)  { c.JSON(200, nil) }
func deleteUser(c *gin.Context)  { c.JSON(204, nil) }

// GinMiddleware gin 中间件
func GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

// GRPCDemo gRPC 调用
//nolint:staticcheck
func GRPCDemo(conn *grpc.ClientConn) {
	// 模拟 gRPC 桩调用
	// 实际场景使用 protoc 生成的桩代码
	client := NewUserServiceClient(conn)
	user, err := client.GetUser(context.Background(), &GetUserRequest{Id: 1})
	if err != nil {
		log.Fatal(err)
	}
	_ = user
}

// UserServiceClient gRPC 桩类型
type UserServiceClient struct{}

func NewUserServiceClient(cc *grpc.ClientConn) *UserServiceClient {
	return &UserServiceClient{}
}

func (c *UserServiceClient) GetUser(ctx context.Context, req *GetUserRequest) (*GetUserResponse, error) {
	return nil, nil
}

type GetUserRequest struct {
	Id int64
}
type GetUserResponse struct {
	Name string
}

// SQLDemo SQL 调用（Supabase RPC）
func SQLDemo(client *supabase.Client) {
	client.rpc("get_users", map[string]any{})
	client.rpc("get_user_by_id", map[string]any{"id": 1})
}

// SQLDatabaseSQL 使用 database/sql
func SQLDatabaseSQL() {
	db, _ := sql.Open("postgres", "")
	rows, _ := db.Query("SELECT id, name FROM users WHERE active = $1", true)
	_ = rows
}

// PubSubNats NATS 发布订阅
func PubSubNats(nc *nats.Conn) {
	// 发布
	nc.Publish("orders.created", []byte(`{"id":1}`))

	// 订阅
	nc.Subscribe("orders.created", func(msg *nats.Msg) {
		fmt.Println("received:", string(msg.Data))
	})
}

// ConfigKeyDemo 配置键读取
func ConfigKeyDemo() {
	// 环境变量
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")

	// 使用 viper 风格获取配置
	_ = dbHost
	_ = dbPort
}

// ObservabilityDemo 可观测性
func ObservabilityDemo() {
	// 日志
	log.Println("server starting")
	log.Printf("user %s logged in", "admin")

	// zap 日志
	logger, _ := zap.NewProduction()
	logger.Info("user_action",
		zap.String("action", "login"),
		zap.Int("user_id", 42),
	)
	_ = logger
}

// ObservabilityWithReturn 带返回值的观测
func ObservabilityWithReturn() error {
	log.Printf("processing request")
	return errors.New("processing failed")
}

// StringMetricDemo 指标字符串
func StringMetricDemo() {
	_ = "http_requests_total"
	_ = "db_query_duration_seconds"
}

// WebsocketUpgrade WebSocket 升级
func WebsocketUpgrade(w http.ResponseWriter, r *http.Request) {
	// 模拟 WebSocket 升级
	// hijacker := w.(http.Hijacker)
	_ = w
	_ = r
}

// FlagsOrFeatureCheck 功能标志检测
func FlagsOrFeatureCheck() {
	// 模拟特性开关检查
	if os.Getenv("FEATURE_NEW_UI") == "true" {
		fmt.Println("new UI enabled")
	}
}

// KeyedElementStruct 键值元素结构体字面量
type StatusInfo struct {
	Code    int
	Message string
}

// KeyedElementRef 键值元素引用
func KeyedElementRef(si StatusInfo) StatusInfo {
	return StatusInfo{
		Code:    si.Code,
		Message: si.Message,
	}
}

// KeyedElementString 键值元素字符串
func KeyedElementString() StatusInfo {
	return StatusInfo{
		Code:    200,
		Message: "OK",
	}
}

// KeyedElementSelector 键值元素选择器
type ExtraInfo struct {
	StatusCode int
	StatusText string
}

func KeyedElementSelector(ei ExtraInfo) StatusInfo {
	return StatusInfo{
		Code:    ei.StatusCode,
		Message: ei.StatusText,
	}
}

// ORMModel ORM 模型
type Product struct {
	ID    int64  `gorm:"primaryKey"`
	Name  string `gorm:"column:product_name"`
	Price float64
}

// TableName ORM 自定义表名
func (Product) TableName() string {
	return "shop_products"
}

// TimeValue time.Time 字面量
func TimeValue() time.Time {
	return time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
}

// ChanType 通道类型引用
func ChanType() chan int {
	return make(chan int, 5)
}

// GoGeneratePragma go:generate 指令
//go:generate echo "generated"

func GoGenerateDemo() {}
