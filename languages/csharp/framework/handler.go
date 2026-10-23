package framework

import sitter "github.com/winezer0/parser/tsitter"

// Handler emits framework facts using declaration ownership supplied by the language root.
type Handler struct {
	OwnerAt     func(*sitter.Node) string
	OwnerAtByte func(uint32) string
	Container   func(*sitter.Node) *sitter.Node
}
