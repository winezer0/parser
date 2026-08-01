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
	funcRanges := h.buildRustFuncRanges(result)
	for _, m := range matches {
		level, ok := rustTracingLevels[m.macroName]
		if !ok {
			continue
		}
		msg := extractRustFirstStringArg(m.argsNode, m.src)
		name := fmt.Sprintf("log.%s", level)
		if msg != "" {
			node := &basetypes.Node{
				Kind:      basetypes.KindEvent,
				Name:      name,
				FilePath:  filePath,
				StartLine: m.line,
				EndLine:   m.line,
				Language:  basetypes.LanguageRust,
				Meta:      map[string]any{basetypes.MetaLevel: level, basetypes.MetaMessage: msg},
				QualName:  level,
				PkgName:   "log",
				StartCol:  0, EndCol: 0,
			}
			node = em.PrepareNode(node)
			result.AddNode(node)
			callerID := findEnclosingRustFunc(funcRanges, m.line)
			if callerID == "" {
				continue
			}
			edge := &basetypes.Edge{
				From: callerID, To: node.ID,
				Kind: basetypes.EdgeEmits, SourceFile: filePath, Line: m.line,
			}
			result.AddEdge(em.PrepareEdge(edge))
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
	funcRanges := h.buildRustFuncRanges(result)
	for _, c := range calls {
		role, ok := rustChannelMethods[c.name]
		if !ok {
			continue
		}
		callerID := findEnclosingRustFunc(funcRanges, c.line)
		if callerID == "" {
			continue
		}
		channelName := c.receiver
		if channelName == "" {
			channelName = "unknown"
		}
		kind := basetypes.KindEvent
		node := &basetypes.Node{
			Kind:      kind,
			Name:      fmt.Sprintf("channel.%s", c.name),
			FilePath:  filePath,
			StartLine: c.line,
			EndLine:   c.line,
			Language:  basetypes.LanguageRust,
			Meta:      map[string]any{basetypes.MetaChannel: channelName, basetypes.MetaOperation: c.name},
			QualName:  channelName,
			PkgName:   "channel",
			StartCol:  0, EndCol: 0,
		}
		node = em.PrepareNode(node)
		if _, already := h.findNodeByID(result, node.ID); !already {
			result.AddNode(node)
		}
		edgeKind := basetypes.EdgeEmits
		if role == "listens" {
			edgeKind = basetypes.EdgeListensOn
		}
		edge := &basetypes.Edge{
			From: callerID, To: node.ID,
			Kind: edgeKind, SourceFile: filePath, Line: c.line,
		}
		result.AddEdge(em.PrepareEdge(edge))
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
	src       []byte
	line      int
}
