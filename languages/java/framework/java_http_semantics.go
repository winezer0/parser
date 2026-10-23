package framework

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// Java HTTP handler body semantic category constants
const (
	SemanticQueryGet       = "query_get"
	SemanticPathValue      = "path_value"
	SemanticRequestBinding = "request_binding"
	SemanticResponseEncode = "response_encode"
	SemanticStatusWrite    = "status_write"
	SemanticHTTPClient     = "http_client"
)

// ClassifyCall returns HTTP semantics supported by the receiver type and imports.
func ClassifyCall(fn *sitter.Node, src []byte, imports []basetypes.ImportBindingFact, receiverType string) basetypes.FlowSemanticFact {
	if fn == nil {
		return basetypes.FlowSemanticFact{}
	}
	switch fn.Type() {
	case "method_invocation":
		return classifyJavaMethodCall(fn, src, imports, receiverType)
	}
	return basetypes.FlowSemanticFact{}
}

// classifyJavaMethodCall classifies known HTTP API calls.
func classifyJavaMethodCall(fn *sitter.Node, src []byte, imports []basetypes.ImportBindingFact, receiverType string) basetypes.FlowSemanticFact {
	obj := fn.ChildByFieldName("object")
	nameNode := fn.ChildByFieldName("name")
	if nameNode == nil {
		return basetypes.FlowSemanticFact{}
	}
	method := nameNode.Content(src)

	// Classify only receivers backed by a known API type and import.
	if obj != nil {
		objText := strings.TrimSpace(obj.Content(src))
		if javaHTTPTypeMatches(receiverType, imports, "jakarta.servlet.http.HttpServletRequest", "javax.servlet.http.HttpServletRequest") {
			switch method {
			case "getParameter", "getQueryString":
				return basetypes.FlowSemanticFact{Category: SemanticQueryGet, Helper: objText + "." + method}
			case "getHeader":
				return basetypes.FlowSemanticFact{Category: SemanticQueryGet, Helper: objText + "." + method}
			case "getBody", "getInputStream":
				return basetypes.FlowSemanticFact{Category: SemanticRequestBinding, Helper: objText + "." + method}
			}
		}
		if javaHTTPTypeMatches(receiverType, imports, "jakarta.servlet.http.HttpServletResponse", "javax.servlet.http.HttpServletResponse") {
			switch method {
			case "getWriter", "getOutputStream", "setStatus", "sendError":
				return basetypes.FlowSemanticFact{Category: SemanticResponseEncode, Helper: objText + "." + method}
			}
		}
	}

	// ResponseEntity builder methods
	if method == "ok" || method == "status" || method == "body" {
		if obj != nil {
			receiver := strings.TrimSpace(obj.Content(src))
			if javaIsSpringResponseEntity(receiver, imports) {
				return basetypes.FlowSemanticFact{Category: SemanticResponseEncode, Helper: "ResponseEntity." + method}
			}
		}
	}
	// Consumer HTTP client: RestTemplate.getForObject, WebClient.get, HttpClient.send
	if isJavaHTTPMethod(method) {
		if obj != nil {
			objText := strings.TrimSpace(obj.Content(src))
			if javaHTTPTypeMatches(receiverType, imports,
				"org.springframework.web.client.RestTemplate",
				"org.springframework.web.reactive.function.client.WebClient",
				"java.net.http.HttpClient",
				"org.apache.hc.client5.http.impl.classic.CloseableHttpClient") {
				return basetypes.FlowSemanticFact{Category: SemanticHTTPClient, Helper: objText + "." + method}
			}
		}
	}

	return basetypes.FlowSemanticFact{}
}

// javaHTTPTypeMatches requires an exact fully qualified type or import binding.
func javaHTTPTypeMatches(receiverType string, imports []basetypes.ImportBindingFact, paths ...string) bool {
	for _, full := range paths {
		if receiverType == full {
			return true
		}
		short := full[strings.LastIndex(full, ".")+1:]
		if receiverType != short {
			continue
		}
		for _, binding := range imports {
			if binding.LocalName == short && strings.ReplaceAll(binding.ImportPath, "/", ".") == full {
				return true
			}
		}
	}
	return false
}

// javaIsSpringResponseEntity requires an explicit import or fully qualified type.
func javaIsSpringResponseEntity(receiver string, imports []basetypes.ImportBindingFact) bool {
	const qualified = "org.springframework.http.ResponseEntity"
	if receiver == qualified || strings.HasPrefix(receiver, qualified+".") {
		return true
	}
	if receiver != "ResponseEntity" && !strings.HasPrefix(receiver, "ResponseEntity.") {
		return false
	}
	for _, binding := range imports {
		path := strings.ReplaceAll(binding.ImportPath, ".", "/")
		if path == "org/springframework/http/ResponseEntity" && binding.LocalName == "ResponseEntity" {
			return true
		}
		if path == "org/springframework/http/*" && binding.BindingKind == basetypes.ImportBindingKindWildcard {
			return true
		}
	}
	return false
}

// isJavaHTTPMethod recognizes supported HTTP client operations.
func isJavaHTTPMethod(m string) bool {
	switch m {
	case "getForObject", "getForEntity", "postForObject", "postForEntity",
		"put", "delete", "patch", "exchange", "execute",
		"get", "post", "send", "sendAsync":
		return true
	}
	return false
}
