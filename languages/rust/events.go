package rust

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

var rustTracingLevels = map[string]string{
	"trace": "trace",
	"debug": "debug",
	"info":  "info",
	"warn":  "warn",
	"error": "error",
}

func extractRustFirstStringArg(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "string_literal" {
			raw := child.Content(src)
			raw = strings.Trim(raw, "\"")
			return raw
		}
	}
	return ""
}

func (h *RustHandler) emitRustTracingEvents(em *tsemitter.NodeEmitter, matches []tracingMatch) {
	filePath := em.FilePath
	result := em.Result
	if len(matches) == 0 {
		return
	}
	functionBodies := h.rustFunctionBodies(em, nil)
	for _, m := range matches {
		level, ok := rustTracingLevels[m.macroName]
		if !ok || m.node == nil {
			continue
		}
		msg := extractRustFirstStringArg(m.argsNode, m.src)
		name := fmt.Sprintf("log.%s", level)
		if msg != "" {
			startCol := basetypes.SourceColumnFromTreeSitterColumn(m.node.StartPoint().Column)
			node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
				Kind: basetypes.KindEvent, Name: name, FilePath: filePath,
				StartLine: m.line, StartCol: startCol, EndLine: m.line, Language: basetypes.LanguageRust,
				Meta:     map[string]any{basetypes.MetaLevel: level, basetypes.MetaMessage: msg},
				QualName: level, PkgName: "log",
			})
			result.AddNode(node)
			callerID := functionBodies.FindEnclosingFuncAtByte(m.node.StartByte())
			if callerID == "" {
				continue
			}
			result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: callerID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
				Kind: basetypes.EdgeEmits, Line: m.line, SourceNode: m.node,
			}))
		}
	}
}

var rustChannelMethods = map[string]string{
	"send":     "emits",
	"try_send": "emits",
	"recv":     "listens",
	"try_recv": "listens",
}

func (h *RustHandler) emitRustChannelEvents(em *tsemitter.NodeEmitter, calls []rustDeferredCall) {
	filePath := em.FilePath
	result := em.Result
	if len(calls) == 0 {
		return
	}
	functionBodies := h.rustFunctionBodies(em, nil)
	for _, c := range calls {
		role, ok := rustChannelMethods[c.name]
		if !ok {
			continue
		}
		if c.node == nil {
			continue
		}
		callerID := functionBodies.FindEnclosingFuncAtByte(c.node.StartByte())
		if callerID == "" {
			continue
		}
		channelName := c.receiver
		if channelName == "" {
			channelName = "unknown"
		}
		kind := basetypes.KindEvent
		startCol := basetypes.SourceColumnFromTreeSitterColumn(c.node.StartPoint().Column)
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: kind, Name: fmt.Sprintf("channel.%s", c.name), FilePath: filePath,
			StartLine: c.line, StartCol: startCol, EndLine: c.line, Language: basetypes.LanguageRust,
			Meta:     map[string]any{basetypes.MetaChannel: channelName, basetypes.MetaOperation: c.name},
			QualName: channelName, PkgName: "channel",
		})
		if _, already := h.findNodeByID(result, node.ID); !already {
			result.AddNode(node)
		}
		edgeKind := basetypes.EdgeEmits
		if role == "listens" {
			edgeKind = basetypes.EdgeListensOn
		}
		result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: callerID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
			Kind: edgeKind, Line: c.line, SourceNode: c.node,
		}))
	}
}

func (h *RustHandler) findNodeByID(result *basetypes.ExtractionResult, id string) (*basetypes.Node, bool) {
	for _, n := range result.Nodes {
		if n.ID == id {
			return n, true
		}
	}
	return nil, false
}

type tracingMatch struct {
	macroName string
	argsNode  *sitter.Node
	node      *sitter.Node
	src       []byte
	line      int
}
