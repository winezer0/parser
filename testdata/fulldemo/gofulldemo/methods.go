package gofulldemo

import (
	"fmt"
)

// 值接收器方法
func (u User) Greeting() string {
	return fmt.Sprintf("Hello, %s", u.Name)
}

// 指针接收器方法
func (u *User) SetName(name string) {
	u.Name = name
}

// 方法返回 error
func (u *User) Validate() error {
	if u.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	return nil
}

// 带泛型接收器的方法
func (c Container[T]) GetValue() T {
	return c.Value
}

// 接口方法实现
func (u User) Read(p []byte) (int, error) {
	copy(p, u.Name)
	return len(u.Name), nil
}

// 嵌入结构体的提升方法
func (a AdminUser) DisplayRole() string {
	return fmt.Sprintf("Admin role: %s", a.Role)
}

// 私有方法
func (u *User) encryptPassword() {
	_ = "encrypted"
}

// 方法调用其他方法
func (u *User) FullGreeting() string {
	greeting := u.Greeting()
	if err := u.Validate(); err != nil {
		return "invalid user"
	}
	return greeting
}
