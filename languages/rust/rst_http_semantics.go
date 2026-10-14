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
	case "identifier", "scoped_identifier":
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
		switch valText {
		// Actix: HttpRequest / web::Path / web::Query
		case "query", "Query", "web::Query", "axum::extract::Query":
			return rustCallSemantics{category: rustSemanticQueryGet, helper: valText + "." + method}
		case "path", "Path", "web::Path", "axum::extract::Path":
			return rustCallSemantics{category: rustSemanticPathValue, helper: valText + "." + method}
		case "json", "Json", "payload", "web::Json", "axum::extract::Json":
			return rustCallSemantics{category: rustSemanticRequestBinding, helper: valText + "." + method}
		// Axum: extract::Path / extract::Query / extract::Json
		case "Extension", "State", "axum::extract::Extension", "axum::extract::State":
			return rustCallSemantics{}
		}
	}

	// Only a scoped framework response constructor is enough evidence.
	if (method == "json" || method == "into_response") && value != nil {
		valText := strings.TrimSpace(value.Content(src))
		if strings.HasPrefix(valText, "actix_web::HttpResponse::") || strings.HasPrefix(valText, "axum::Json(") || strings.HasPrefix(valText, "actix_web::web::Json(") {
			return rustCallSemantics{category: rustSemanticResponseEncode, helper: method}
		}
	}

	// Consumer HTTP client: reqwest::get(url), ureq::get(url)
	if isRustHTTPMethod(method) {
		if value != nil {
			valText := strings.TrimSpace(value.Content(src))
			if valText == "reqwest::Client" || valText == "ureq::Agent" || valText == "hyper::Client" {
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
	for _, prefix := range []string{"reqwest::", "ureq::"} {
		if strings.HasPrefix(name, prefix) && isRustHTTPMethod(strings.TrimPrefix(name, prefix)) {
			return rustCallSemantics{category: rustSemanticHTTPClient, helper: name}
		}
	}
	return rustCallSemantics{}
}
