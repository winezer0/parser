package gofulldemo

import (
	"errors"
	"fmt"
)

// SimpleFunction 简单函数
func SimpleFunction() {
	fmt.Println("hello")
}

// FunctionWithParams 带参数的函数
func FunctionWithParams(name string, age int) string {
	result := fmt.Sprintf("%s is %d years old", name, age)
	return result
}

// FunctionWithVariadic 变参函数
func FunctionWithVariadic(items ...int) int {
	sum := 0
	for _, v := range items {
		sum += v
	}
	return sum
}

// FunctionWithMultiReturn 多返回值函数
func FunctionWithMultiReturn() (int, error) {
	return 42, nil
}

// FunctionReturningError 返回 error 的函数
func FunctionReturningError() error {
	return errors.New("something went wrong")
}

// FunctionWithNamedReturns 命名返回值
func FunctionWithNamedReturns() (result string, err error) {
	result = "ok"
	err = nil
	return
}

// FunctionWithDocComment 带文档注释的函数
// Divide performs integer division of a by b.
// Returns an error when b is zero.
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// 私有函数
func internalHelper() {
	_ = "internal"
}

// GenericFunction 泛型函数
func GenericFunction[T any](items []T) T {
	var zero T
	if len(items) > 0 {
		return items[0]
	}
	return zero
}

// GenericFunctionWithConstraint 带约束的泛型函数
func GenericFunctionWithConstraint[T ~int | ~float64](a, b T) T {
	return a + b
}
