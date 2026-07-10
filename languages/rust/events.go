package rust

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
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

func (h *RustHandler) emitRustTracingEvents(em *basetypes.NodeEmitter, matches []tracingMatch) {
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
			eventID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: msg, QualName: level, PkgName: "log", IsResolved: true}.ToNodeID()
			node := &basetypes.Node{
				ID: eventID, Kind: basetypes.KindEvent, Name: name,
				FilePath: filePath, StartLine: m.line, EndLine: m.line,
				Language: basetypes.LanguageRust,
				Meta:     map[string]any{basetypes.MetaLevel: level, basetypes.MetaMessage: msg},
				StartCol: 0, EndCol: 0,
			}
			result.AddNode(node)
			callerID := findEnclosingRustFunc(funcRanges, m.line)
			if callerID == "" {
				continue
			}
			edge := &basetypes.Edge{
				From: callerID, To: eventID,
				Kind: basetypes.EdgeEmits, SourceFile: filePath, Line: m.line,
			}
			result.AddEdge(edge)
		}
	}
}

var rustChannelMethods = map[string]string{
	"send":     "emits",
	"try_send": "emits",
	"recv":     "listens",
	"try_recv": "listens",
}

func (h *RustHandler) emitRustChannelEvents(em *basetypes.NodeEmitter, calls []rustDeferredCall) {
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
		eventID := basetypes.ToNode{NodeKind: basetypes.KindEvent, Name: c.name, QualName: channelName, PkgName: "channel", IsResolved: true}.ToNodeID()
		kind := basetypes.KindEvent
		if _, already := h.findNodeByID(result, eventID); !already {
			node := &basetypes.Node{
				ID: eventID, Kind: kind, Name: fmt.Sprintf("channel.%s", c.name),
				FilePath: filePath, StartLine: c.line, EndLine: c.line,
				Language: basetypes.LanguageRust,
				Meta:     map[string]any{basetypes.MetaChannel: channelName, basetypes.MetaOperation: c.name},
				StartCol: 0, EndCol: 0,
			}
			result.AddNode(node)
		}
		edgeKind := basetypes.EdgeEmits
		if role == "listens" {
			edgeKind = basetypes.EdgeListensOn
		}
		edge := &basetypes.Edge{
			From: callerID, To: eventID,
			Kind: edgeKind, SourceFile: filePath, Line: c.line,
		}
		result.AddEdge(edge)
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
