package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// grpcServiceFromClientCtor maps New<Service>Client to <Service>
func grpcServiceFromClientCtor(name string) (string, bool) {
	const pfx, sfx = "New", "Client"
	if len(name) <= len(pfx)+len(sfx) {
		return "", false
	}
	if !strings.HasPrefix(name, pfx) || !strings.HasSuffix(name, sfx) {
		return "", false
	}
	return name[len(pfx) : len(name)-len(sfx)], true
}

// grpcServiceFromRegister maps Register<Service>Server to <Service>
func grpcServiceFromRegister(name string) (string, bool) {
	const pfx, sfx = "Register", "Server"
	if len(name) <= len(pfx)+len(sfx) {
		return "", false
	}
	if !strings.HasPrefix(name, pfx) || !strings.HasSuffix(name, sfx) {
		return "", false
	}
	return name[len(pfx) : len(name)-len(sfx)], true
}

// goGRPCServiceFromConstructor extracts the gRPC service name from the constructor call
func goGRPCServiceFromConstructor(node *sitter.Node, src []byte) (string, bool) {
	if node == nil || node.Type() != "call_expression" {
		return "", false
	}
	fn := node.ChildByFieldName("function")
	if fn == nil {
		return "", false
	}
	var name string
	switch fn.Type() {
	case "identifier":
		name = fn.Content(src)
	case "selector_expression":
		if field := fn.ChildByFieldName("field"); field != nil {
			name = field.Content(src)
		}
	}
	return grpcServiceFromClientCtor(name)
}

// grpcServiceFromInlineChain matches inline chain receiver text
func grpcServiceFromInlineChain(receiver string) (string, bool) {
	open := strings.IndexByte(receiver, '(')
	if open < 0 || !strings.HasSuffix(receiver, ")") {
		return "", false
	}
	depth := 0
	for i := open; i < len(receiver); i++ {
		switch receiver[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 && i != len(receiver)-1 {
				return "", false
			}
		}
	}
	head := receiver[:open]
	if dot := strings.LastIndexByte(head, '.'); dot >= 0 {
		head = head[dot+1:]
	}
	return grpcServiceFromClientCtor(head)
}

// grpcRegisterArgNode identifies gRPC server registration calls
func grpcRegisterArgNode(callNode *sitter.Node, funcName string) (service string, argNode *sitter.Node, ok bool) {
	service, ok = grpcServiceFromRegister(funcName)
	if !ok {
		return "", nil, false
	}
	if callNode == nil || callNode.Type() != "call_expression" {
		return "", nil, false
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil {
		return "", nil, false
	}
	count := 0
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		count++
		if count == 2 {
			return service, c, true
		}
	}
	return "", nil, false
}

// goGRPCImplType extracts the type name from the second parameter registered with the gRPC server
func goGRPCImplType(node *sitter.Node, src []byte, tenv typeEnv) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "unary_expression", "composite_literal", "call_expression":
		return normalizeGoTypeName(inferTypeFromGoExpr(node, src))
	case "identifier":
		return normalizeGoTypeName(tenv[node.Content(src)])
	}
	return ""
}

// applyGoGRPCRegisterMeta resolves the implementation type of the gRPC server registration call
func (h *GoHandler) applyGoGRPCRegisterMeta(edge *basetypes.Edge, c goDeferredCall, src []byte, tenv typeEnv) {
	if edge == nil || c.grpcRegService == "" || c.grpcRegArgNode == nil {
		return
	}
	impl := goGRPCImplType(c.grpcRegArgNode, src, tenv)
	if impl == "" {
		return
	}
	if edge.Meta == nil {
		edge.Meta = map[string]any{}
	}
	edge.Meta[basetypes.MetaGRPCRegisterService] = c.grpcRegService
	edge.Meta[basetypes.MetaGRPCRegisterImpl] = impl
}
