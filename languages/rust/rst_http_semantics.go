package rust

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

const (
	rustSemanticQueryGet       = "query_get"
	rustSemanticPathValue      = "path_value"
	rustSemanticRequestBinding = "request_binding"
	rustSemanticResponseEncode = "response_encode"
	rustSemanticHTTPClient     = "http_client"
)

type rustCallSemantics struct {
	category string
	helper   string
}

// classifyRustCall Analyzes a Rust call node, returns HTTP handler body semantic classification
func classifyRustCall(fn *sitter.Node, src []byte) rustCallSemantics {
	if fn == nil {
		return rustCallSemantics{}
	}
	switch fn.Type() {
	case "field_expression":
		return classifyRustFieldCall(fn, src)
	case "identifier":
		return classifyRustIdentCall(fn, src)
	}
	return rustCallSemantics{}
}

func classifyRustFieldCall(fn *sitter.Node, src []byte) rustCallSemantics {
	field := fn.ChildByFieldName("field")
	if field == nil {
		return rustCallSemantics{}
	}
	method := field.Content(src)
	value := fn.ChildByFieldName("value")

	if value != nil {
		valText := strings.TrimSpace(value.Content(src))
		switch {
		// Actix: HttpRequest / web::Path / web::Query
		case strings.Contains(valText, "query") || strings.Contains(valText, "Query"):
			return rustCallSemantics{category: rustSemanticQueryGet, helper: valText + "." + method}
		case strings.Contains(valText, "path") || strings.Contains(valText, "Path"):
			return rustCallSemantics{category: rustSemanticPathValue, helper: valText + "." + method}
		case strings.Contains(valText, "json") || strings.Contains(valText, "Json") || strings.Contains(valText, "payload"):
			return rustCallSemantics{category: rustSemanticRequestBinding, helper: valText + "." + method}
		// Axum: extract::Path / extract::Query / extract::Json
		case strings.Contains(valText, "Extension") || strings.Contains(valText, "State"):
			return rustCallSemantics{}
		}
	}

	// Json(response) -> response encode
	if method == "json" || method == "into_response" {
		return rustCallSemantics{category: rustSemanticResponseEncode, helper: method}
	}

	// Consumer HTTP client: reqwest::get(url), ureq::get(url)
	if isRustHTTPMethod(method) {
		if value != nil {
			valText := strings.TrimSpace(value.Content(src))
			if strings.Contains(valText, "reqwest") || strings.Contains(valText, "ureq") ||
				strings.Contains(valText, "hyper") || strings.Contains(valText, "Client") {
				return rustCallSemantics{category: rustSemanticHTTPClient, helper: valText + "." + method}
			}
		}
	}

	return rustCallSemantics{}
}

func isRustHTTPMethod(m string) bool {
	switch m {
	case "get", "post", "put", "delete", "patch", "head", "request", "send":
		return true
	}
	return false
}

func classifyRustIdentCall(fn *sitter.Node, src []byte) rustCallSemantics {
	name := fn.Content(src)
	if name == "json" || name == "into_response" {
		return rustCallSemantics{category: rustSemanticResponseEncode, helper: name}
	}
	if strings.HasPrefix(name, "reqwest::") || strings.HasPrefix(name, "ureq::") {
		return rustCallSemantics{category: rustSemanticHTTPClient, helper: name}
	}
	return rustCallSemantics{}
}
