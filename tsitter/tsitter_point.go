package tsitter

import ts "github.com/tree-sitter/go-tree-sitter"

// Point 点位结构体
// 完全对齐 smacker 库的点位结构，行、列均使用 uint32 类型
type Point struct {
	Row    uint32
	Column uint32
}

// 将底层 ts 库的点位对象，转换为当前包统一的 Point 结构体
func fromTSPoint(p ts.Point) Point {
	return Point{Row: uint32(p.Row), Column: uint32(p.Column)}
}
