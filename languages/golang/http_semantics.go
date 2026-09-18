package golang

import (
	"strings"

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
func classifyCall(fn *sitter.Node, src []byte) callSemantics {
	if fn == nil {
		return callSemantics{}
	}
	switch fn.Type() {
	case "selector_expression":
		return classifySelectorCall(fn, src)
	case "identifier":
		return classifyIdentCall(fn, src)
	}
	return callSemantics{}
}

// classifySelectorCall analyzes calls of the form x.Method(...)
func classifySelectorCall(fn *sitter.Node, src []byte) callSemantics {
	field := fn.ChildByFieldName("field")
	if field == nil {
		return callSemantics{}
	}
	method := field.Content(src)
	recv := fn.ChildByFieldName("operand")

	switch method {
	// --- Query/Param accessors ---
	case "FormValue", "PostFormValue":
		return callSemantics{
			category: semanticFormValue,
			helper:   method,
		}
	case "PathValue":
		return callSemantics{
			category: semanticPathValue,
			helper:   method,
		}
	case "GetQuery":
		return callSemantics{category: semanticQueryGet, helper: method}
	case "Get":
		if recv != nil {
			rt := strings.TrimSpace(recv.Content(src))
			if strings.HasSuffix(rt, ".Header") {
				return callSemantics{category: semanticHeaderValue, helper: "Header.Get"}
			}
			if strings.HasSuffix(rt, ".URL.Query()") || strings.HasSuffix(rt, ".Query()") {
				return callSemantics{category: semanticQueryGet, helper: "URL.Query().Get"}
			}
			// Consumer HTTP client: http.Get(url), client.Get(url)
			if strings.HasPrefix(rt, "http.") || strings.Contains(rt, "Client") ||
				strings.Contains(rt, "resty") || strings.Contains(rt, "req") {
				return callSemantics{category: semanticHTTPClient, helper: rt + ".Get"}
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
		if strings.HasPrefix(recvText, "http.") || strings.Contains(recvText, "Client") ||
			strings.Contains(recvText, "resty") || strings.Contains(recvText, "req") {
			return callSemantics{category: semanticHTTPClient, helper: recvText + "." + method}
		}
	}

	return callSemantics{}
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
