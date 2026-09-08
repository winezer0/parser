package langutils

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

var (
	commonJSNamedExport  = regexp.MustCompile(`^\s*(?:module\.)?exports\.[A-Za-z_$][\w$]*\s*=\s*([A-Za-z_$][\w$]*)\s*;?\s*$`)
	commonJSValueExport  = regexp.MustCompile(`^\s*module\.exports\s*=\s*([A-Za-z_$][\w$]*)\s*;?\s*$`)
	commonJSObjectExport = regexp.MustCompile(`^\s*module\.exports\s*=\s*\{([\s\S]*)\}\s*;?\s*$`)
)

// StampCallableExports applies module-level export statements to callable nodes.
func StampCallableExports(root *sitter.Node, src []byte, nodes []*basetypes.Node, commonJS bool) {
	exported := make(map[string]struct{})
	walkExportStatements(root, src, exported)
	if commonJS {
		walkCommonJSAssignments(root, src, exported)
	}
	for _, node := range nodes {
		if node == nil || node.Kind != basetypes.KindFunction {
			continue
		}
		if _, ok := exported[node.Name]; !ok {
			continue
		}
		if node.Meta == nil {
			node.Meta = make(map[string]any)
		}
		node.Meta[basetypes.MetaIsExported] = true
		node.Meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
	}
}

// walkExportStatements collects ECMAScript export declarations.
func walkExportStatements(node *sitter.Node, src []byte, exported map[string]struct{}) {
	if node == nil {
		return
	}
	if node.Type() == "export_statement" {
		collectNamedExports(node.Content(src), exported)
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		walkExportStatements(node.NamedChild(index), src, exported)
	}
}

// collectNamedExports records local names from one named export statement.
func collectNamedExports(statement string, exported map[string]struct{}) {
	if strings.Contains(statement, " from ") {
		return
	}
	start, end := strings.Index(statement, "{"), strings.LastIndex(statement, "}")
	if start < 0 || end <= start {
		return
	}
	for _, item := range strings.Split(statement[start+1:end], ",") {
		fields := strings.Fields(strings.TrimSpace(item))
		if len(fields) > 0 && isJSImportIdentifier(fields[0]) {
			exported[fields[0]] = struct{}{}
		}
	}
}

// walkCommonJSAssignments collects exports from assignment-expression nodes.
func walkCommonJSAssignments(node *sitter.Node, src []byte, exported map[string]struct{}) {
	if node == nil {
		return
	}
	if node.Type() == "assignment_expression" {
		collectCommonJSAssignment(node.Content(src), exported)
	}
	for index := 0; index < int(node.NamedChildCount()); index++ {
		walkCommonJSAssignments(node.NamedChild(index), src, exported)
	}
}

// collectCommonJSAssignment records callable values exported by one assignment.
func collectCommonJSAssignment(assignment string, exported map[string]struct{}) {
	if match := commonJSNamedExport.FindStringSubmatch(assignment); len(match) > 0 {
		exported[match[1]] = struct{}{}
		return
	}
	if match := commonJSValueExport.FindStringSubmatch(assignment); len(match) > 0 {
		exported[match[1]] = struct{}{}
		return
	}
	match := commonJSObjectExport.FindStringSubmatch(assignment)
	if len(match) == 0 {
		return
	}
	for _, item := range strings.Split(match[1], ",") {
		parts := strings.SplitN(strings.TrimSpace(item), ":", 2)
		value := strings.TrimSpace(parts[len(parts)-1])
		if isJSImportIdentifier(value) {
			exported[value] = struct{}{}
		}
	}
}

// isJSImportIdentifier reports whether value is a simple JavaScript identifier.
func isJSImportIdentifier(value string) bool {
	if value == "" {
		return false
	}
	for index, r := range value {
		if !(r == '_' || r == '$' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || index > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
