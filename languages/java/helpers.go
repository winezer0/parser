package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- Helper functions ---

type javaCallReceiverContext struct {
	src    []byte
	result *basetypes.ExtractionResult
	owners map[uintptr]string
}

// resolveJavaCallReceiverType derives receiver evidence from authoritative name facts.
func (h *JavaHandler) resolveJavaCallReceiverType(receiver string, callNode *sitter.Node, context javaCallReceiverContext) (string, string) {
	baseType := func(base string) string {
		if base == "this" || base == "super" {
			return javaEnclosingReceiver(callNode, context.src)
		}
		typed, _ := javaLexicalReceiverType(context.result, callNode, base)
		return typed
	}
	if callNode != nil {
		object := callNode.ChildByFieldName("object")
		if typed := javasyntax.ConstructedReceiverType(object, context.src); typed != "" {
			return typed, basetypes.ReceiverEvidenceTyped
		}
		if object != nil && (object.Type() == "field_access" || object.Type() == "method_invocation") {
			typed := javaChainedReceiverType(object, context.src, h.buildJavaFieldInfoIndex(context.result), baseType)
			if typed != "" {
				return typed, basetypes.ReceiverEvidenceTyped
			}
			root := strings.SplitN(receiver, ".", 2)[0]
			if object.Type() == "method_invocation" && javaLexicalLookup(context.result, callNode, root, basetypes.LexicalNamespaceValue).State == basetypes.LexicalAbsent {
				return javaReceiverRootType(receiver), basetypes.ReceiverEvidenceExplicit
			}
			return "", basetypes.ReceiverEvidenceNone
		}
	}
	if receiver == "this" || receiver == "super" {
		return baseType(receiver), basetypes.ReceiverEvidenceTyped
	}
	if typed, occupied := javaLexicalReceiverType(context.result, callNode, receiver); occupied {
		if javaLexicalLookup(context.result, callNode, receiver, basetypes.LexicalNamespaceValue).State == basetypes.LexicalAbsent {
			return typed, basetypes.ReceiverEvidenceExplicit
		}
		return typed, basetypes.ReceiverEvidenceTyped
	}
	return javaReceiverRootType(receiver), basetypes.ReceiverEvidenceExplicit
}

// javaEnclosingReceiver returns the exact lexical class for this and member lookup.
func javaEnclosingReceiver(node *sitter.Node, src []byte) string {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() == "class_declaration" || current.Type() == "interface_declaration" || current.Type() == "enum_declaration" || current.Type() == "record_declaration" {
			return javasyntax.IdentifierName(current, src)
		}
	}
	return ""
}

func javaReceiverRootType(receiver string) string {
	receiver = strings.TrimSpace(receiver)
	if receiver == "" {
		return ""
	}
	if strings.HasPrefix(receiver, "new ") {
		return javaNewReceiverType(receiver)
	}
	if idx := strings.Index(receiver, "."); idx >= 0 {
		receiver = receiver[:idx]
	}
	return javasyntax.NormalizeTypeName(receiver)
}

func javaNewReceiverType(receiver string) string {
	receiver = strings.TrimSpace(strings.TrimPrefix(receiver, "new "))
	if idx := strings.Index(receiver, "("); idx >= 0 {
		receiver = receiver[:idx]
	}
	return javasyntax.NormalizeTypeName(receiver)
}

// toLowerableSet creates a string set with optional lowercase conversion
func toLowerableSet(in []string, lower bool) map[string]bool {
	if len(in) == 0 {
		return nil
	}
	m := make(map[string]bool, len(in))
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			if lower {
				s = strings.ToLower(s)
			}
			m[s] = true
		}
	}
	if len(m) == 0 {
		return nil
	}
	return m
}

// buildFuncRanges builds the shared function range index.
func buildFuncRanges(result *basetypes.ExtractionResult) *funcRange {
	return basetypes.BuildFuncRangeIndex(result)
}

func stampScopePkg(result *basetypes.ExtractionResult, pkg string) {
	if pkg == "" {
		return
	}
	for _, n := range result.Nodes {
		if n == nil {
			continue
		}
		switch n.Kind {
		case basetypes.KindType, basetypes.KindInterface, basetypes.KindMethod, basetypes.KindField,
			basetypes.KindConstant, basetypes.KindVariable, basetypes.KindEnumMember:
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaScopePkg] = pkg
		}
	}
}
