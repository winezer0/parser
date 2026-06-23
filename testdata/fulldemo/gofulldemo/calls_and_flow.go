package gofulldemo

import (
	"fmt"
	"time"
)

// FieldReadWriteDemo 字段读写演示
type FieldReadWriteDemo struct {
	Counter int
	Label   string
	Data    map[string]string
}

// FieldReadWrite 字段读写操作
func (d *FieldReadWriteDemo) FieldReadWrite(value int) (int, string) {
	// 写操作：赋值
	d.Counter = value
	d.Label = "updated"

	// 复合赋值写
	d.Counter += 1

	// 自增写
	d.Counter++

	// 返回值读
	return d.Counter, d.Label
}

// ReadFieldsInReturn 返回值中的字段读取
func (d *FieldReadWriteDemo) ReadFieldsInReturn() (int, string) {
	return d.Counter, d.Label
}

// ReadFieldsInArg 参数中的字段读取
func (d *FieldReadWriteDemo) ReadFieldsInArg() {
	PrintValues(d.Counter, d.Label)
}

// PrintValues 参数打印演示函数
func PrintValues(vals ...any) {
	for _, v := range vals {
		fmt.Println(v)
	}
}

// CompositeLiteralDemo 复合字面量
func CompositeLiteralDemo() User {
	u := User{
		ID:   1,
		Name: "Alice",
	}
	return u
}

// CompositeLiteralQualified 限定名复合字面量
func CompositeLiteralQualified() {
	_ = time.Time{}
}

// ClosureDemo 闭包捕获
func ClosureDemo() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// GoroutineSpawn 协程启动
func GoroutineSpawn() {
	go func() {
		fmt.Println("background work")
	}()
	go SimpleFunction()
}

// ChannelDemo 通道操作
func ChannelDemo() {
	ch := make(chan int, 1)
	ch2 := make(chan string)

	// 发送
	ch <- 42

	// 接收
	val := <-ch
	_ = val

	// 裸接收（standalone receive expression）
	<-ch

	// select 中的接收
	select {
	case v := <-ch:
		_ = v
	case ch2 <- "done":
	default:
	}
}

// TypeAssertionDemo 类型断言
func TypeAssertionDemo(v any) {
	if s, ok := v.(string); ok {
		_ = s
	}
	if n, ok := v.(User); ok {
		_ = n.ID
	}
}

// TypeSwitchDemo 类型 switch
func TypeSwitchDemo(v any) {
	switch x := v.(type) {
	case int:
		_ = x
	case string:
		_ = x
	default:
		_ = x
	}
}

// DeferClosure defer 闭包
func DeferClosure() {
	x := 10
	defer func() {
		fmt.Println(x)
	}()
}

// VarDeclBlock 变量声明块
func VarDeclBlock() {
	var (
		a int    = 1
		b string = "two"
	)
	_, _ = a, b
}

// ShortVar 短变量声明
func ShortVar() {
	msg := "hello"
	count := 5
	_, _ = msg, count
}
