package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// semanticCategory defines calling semantic classification constants, corresponding to BindingKind in BodyFacts
const (
	semanticFormValue      = "form_value"
	semanticPathValue      = "path_value"
	semanticHeaderValue    = "header_value"
	semanticQueryGet       = "query_get"
	semanticRequestBinding = "request_binding"
	semanticResponseEncode = "response_encode"
	semanticStatusWrite    = "status_write"
	semanticHTTPClient     = "http_client" // consumer-side HTTP calls
)

// callSemantics saves the semantic classification results of a single call expression
type callSemantics struct {
	category string // Semantic classification constant; empty means non-HTTP semantic call
	helper   string // Helper function or method name
	queryKey string // Query parameter key (FormValue("key") -> "key")
	bindVar  string // Request binding target variable name
}

// classifyCall analyzes the function node of call_expression and returns the semantic classification of HTTP handler body
// Pass in the fn node (the "function" sub-node of call_expression) and source code
func classifyCall(fn *sitter.Node, src []byte, imports map[string]string, lookupReceiverType func(string) string, index basetypes.LexicalQuery) callSemantics {
	if fn == nil {
		return callSemantics{}
	}
	switch fn.Type() {
	case "selector_expression":
		return classifySelectorCall(fn, src, imports, lookupReceiverType, index)
	case "identifier":
		return classifyIdentCall(fn, src)
	}
	return callSemantics{}
}

// classifySelectorCall analyzes calls of the form x.Method(...)
func classifySelectorCall(fn *sitter.Node, src []byte, imports map[string]string, lookupReceiverType func(string) string, index basetypes.LexicalQuery) callSemantics {
	field := fn.ChildByFieldName("field")
	if field == nil {
		return callSemantics{}
	}
	method := field.Content(src)
	recv := fn.ChildByFieldName("operand")
	receiverType := ""
	if recv != nil && lookupReceiverType != nil {
		receiverType = lookupReceiverType(strings.TrimSpace(recv.Content(src)))
	}

	switch method {
	// --- Query/Param accessors ---
	case "FormValue", "PostFormValue":
		if recv != nil && goHTTPRequestReceiver(strings.TrimSpace(recv.Content(src)), imports, lookupReceiverType) {
			return callSemantics{
				category: semanticFormValue,
				helper:   method,
			}
		}
	case "PathValue":
		if recv != nil && goHTTPRequestReceiver(strings.TrimSpace(recv.Content(src)), imports, lookupReceiverType) {
			return callSemantics{
				category: semanticPathValue,
				helper:   method,
			}
		}
	case "GetQuery":
		return callSemantics{category: semanticQueryGet, helper: method}
	case "Get":
		if recv != nil {
			rt := strings.TrimSpace(recv.Content(src))
			if goHTTPRequestHeaderReceiver(rt, imports, lookupReceiverType) {
				return callSemantics{category: semanticHeaderValue, helper: "Header.Get"}
			}
			if goHTTPRequestQueryReceiver(rt, imports, lookupReceiverType) {
				return callSemantics{category: semanticQueryGet, helper: "URL.Query().Get"}
			}
			// Package calls require an actual net/http import binding.
			if imports[rt] == "net/http" && !goImportAliasShadowedAt(fn, index, rt) {
				return callSemantics{category: semanticHTTPClient, helper: rt + ".Get"}
			}
			if goHTTPClientReceiverType(receiverType, imports) || goHTTPClientReceiverExpression(rt, imports) {
				return callSemantics{category: semanticHTTPClient, helper: "Client.Get"}
			}
		}

	// --- Request binding ---
	case "Decode", "BodyParser", "ShouldBindJSON", "ShouldBindXML",
		"ShouldBindYAML", "ShouldBind", "BindJSON", "BindXML", "BindYAML":
		return callSemantics{
			category: semanticRequestBinding,
			helper:   method,
		}
	case "Bind":
		if recv != nil && recv.Type() == "identifier" {
			name := recv.Content(src)
			if name == "c" || name == "ctx" {
				return callSemantics{category: semanticRequestBinding, helper: "Bind"}
			}
		}

	// --- Response encode ---
	case "Encode":
		if recv != nil {
			recvText := strings.TrimSpace(recv.Content(src))
			if strings.Contains(recvText, "NewEncoder") {
				return callSemantics{category: semanticResponseEncode, helper: "Encode"}
			}
		}
	case "JSON":
		if recv != nil && recv.Type() == "identifier" {
			return callSemantics{category: semanticResponseEncode, helper: "JSON"}
		}

	// --- Status write ---
	case "WriteHeader":
		return callSemantics{category: semanticStatusWrite, helper: "WriteHeader"}
	}

	// Consumer HTTP: client.Post/Do/Put/Delete with http client receiver
	if isConsumerHTTPMethod(method) && recv != nil {
		recvText := strings.TrimSpace(recv.Content(src))
		if imports[recvText] == "net/http" && !goImportAliasShadowedAt(fn, index, recvText) {
			return callSemantics{category: semanticHTTPClient, helper: recvText + "." + method}
		}
		if goHTTPClientReceiverType(receiverType, imports) || goHTTPClientReceiverExpression(recvText, imports) {
			return callSemantics{category: semanticHTTPClient, helper: "Client." + method}
		}
	}

	return callSemantics{}
}

// goHTTPClientReceiverType reports whether a receiver type is the imported net/http Client type.
func goHTTPClientReceiverType(receiverType string, imports map[string]string) bool {
	return goHTTPReceiverType(receiverType, "Client", imports)
}

// goHTTPReceiverType reports whether a receiver type is an imported net/http named type.
func goHTTPReceiverType(receiverType, name string, imports map[string]string) bool {
	receiverType = strings.TrimSpace(strings.TrimPrefix(receiverType, "*"))
	prefix, actualName, found := strings.Cut(receiverType, ".")
	return found && actualName == name && imports[prefix] == "net/http"
}

// goHTTPClientReceiverExpression reports known net/http client expressions with exact library evidence.
func goHTTPClientReceiverExpression(receiver string, imports map[string]string) bool {
	prefix, member, found := strings.Cut(strings.TrimSpace(receiver), ".")
	return found && member == "DefaultClient" && imports[prefix] == "net/http"
}

// goHTTPRequestHeaderReceiver reports whether a Header selector belongs to an imported net/http Request.
func goHTTPRequestHeaderReceiver(receiver string, imports map[string]string, lookupReceiverType func(string) string) bool {
	if lookupReceiverType == nil || !strings.HasSuffix(receiver, ".Header") {
		return false
	}
	root := strings.TrimSuffix(receiver, ".Header")
	return goHTTPRequestType(lookupReceiverType(root), imports)
}

// goHTTPRequestQueryReceiver reports whether a URL query chain belongs to an imported net/http Request.
func goHTTPRequestQueryReceiver(receiver string, imports map[string]string, lookupReceiverType func(string) string) bool {
	if lookupReceiverType == nil || !strings.HasSuffix(receiver, ".URL.Query()") {
		return false
	}
	root := strings.TrimSuffix(receiver, ".URL.Query()")
	return goHTTPRequestType(lookupReceiverType(root), imports)
}

// goHTTPRequestReceiver reports whether a direct receiver has net/http Request type evidence.
func goHTTPRequestReceiver(receiver string, imports map[string]string, lookupReceiverType func(string) string) bool {
	if lookupReceiverType == nil {
		return false
	}
	return goHTTPRequestType(lookupReceiverType(receiver), imports)
}

// goHTTPRequestType recognizes imported and syntactically explicit net/http Request types.
func goHTTPRequestType(receiverType string, imports map[string]string) bool {
	if goHTTPReceiverType(receiverType, "Request", imports) {
		return true
	}
	return strings.TrimSpace(strings.TrimPrefix(receiverType, "*")) == "http.Request"
}

// goImportAliasShadowedAt checks lexical declarations before an imported package call.
func goImportAliasShadowedAt(use *sitter.Node, index basetypes.LexicalQuery, alias string) bool {
	if use == nil || alias == "" {
		return false
	}
	if index == nil {
		return true
	}
	result := index.Lookup(alias, basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(use.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(use.StartPoint().Column)})
	return result.State != basetypes.LexicalBound || result.Binding.Kind != basetypes.LexicalImport
}

func isConsumerHTTPMethod(m string) bool {
	switch m {
	case "Get", "Post", "Put", "Delete", "Patch", "Head", "Do", "NewRequest", "NewRequestWithContext":
		return true
	}
	return false
}

func classifyIdentCall(fn *sitter.Node, src []byte) callSemantics {
	name := fn.Content(src)
	switch name {
	case "WriteJSON", "RespondJSON", "respondJSON", "WriteJson",
		"writeJSON", "renderJSON", "RenderJSON", "sendJSON", "SendJSON", "Render":
		return callSemantics{category: semanticResponseEncode, helper: name}
	case "Unmarshal", "Marshal", "MarshalIndent":
		return callSemantics{category: semanticRequestBinding, helper: name}
	}
	if strings.HasSuffix(name, "JSON") || strings.HasSuffix(name, "Json") {
		return callSemantics{category: semanticResponseEncode, helper: name}
	}
	// Consumer HTTP client: http.Get(url), http.Post(url, ...)
	if strings.HasPrefix(name, "http.") {
		return callSemantics{category: semanticHTTPClient, helper: name}
	}
	return callSemantics{}
}
