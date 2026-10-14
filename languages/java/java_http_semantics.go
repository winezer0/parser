package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// Java HTTP handler body semantic category constants
const (
	javaSemanticQueryGet       = "query_get"
	javaSemanticPathValue      = "path_value"
	javaSemanticRequestBinding = "request_binding"
	javaSemanticResponseEncode = "response_encode"
	javaSemanticStatusWrite    = "status_write"
	javaSemanticHTTPClient     = "http_client"
)

// javaCallSemantics holds Java call semantic classification
type javaCallSemantics struct {
	category string
	helper   string
}

// classifyJavaCall analyzes a Java call node
func classifyJavaCall(fn *sitter.Node, src []byte, imports []basetypes.ImportBindingFact, receiverType string) javaCallSemantics {
	if fn == nil {
		return javaCallSemantics{}
	}
	switch fn.Type() {
	case "method_invocation":
		return classifyJavaMethodCall(fn, src, imports, receiverType)
	}
	return javaCallSemantics{}
}

func classifyJavaMethodCall(fn *sitter.Node, src []byte, imports []basetypes.ImportBindingFact, receiverType string) javaCallSemantics {
	obj := fn.ChildByFieldName("object")
	nameNode := fn.ChildByFieldName("name")
	if nameNode == nil {
		return javaCallSemantics{}
	}
	method := nameNode.Content(src)

	// Classify only receivers backed by a known API type and import.
	if obj != nil {
		objText := strings.TrimSpace(obj.Content(src))
		if javaHTTPTypeMatches(receiverType, imports, "jakarta.servlet.http.HttpServletRequest", "javax.servlet.http.HttpServletRequest") {
			switch method {
			case "getParameter", "getQueryString":
				return javaCallSemantics{category: javaSemanticQueryGet, helper: objText + "." + method}
			case "getHeader":
				return javaCallSemantics{category: javaSemanticQueryGet, helper: objText + "." + method}
			case "getBody", "getInputStream":
				return javaCallSemantics{category: javaSemanticRequestBinding, helper: objText + "." + method}
			}
		}
		if javaHTTPTypeMatches(receiverType, imports, "jakarta.servlet.http.HttpServletResponse", "javax.servlet.http.HttpServletResponse") {
			switch method {
			case "getWriter", "getOutputStream", "setStatus", "sendError":
				return javaCallSemantics{category: javaSemanticResponseEncode, helper: objText + "." + method}
			}
		}
	}

	// ResponseEntity builder methods
	if method == "ok" || method == "status" || method == "body" {
		if obj != nil {
			receiver := strings.TrimSpace(obj.Content(src))
			if javaIsSpringResponseEntity(receiver, imports) {
				return javaCallSemantics{category: javaSemanticResponseEncode, helper: "ResponseEntity." + method}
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
				return javaCallSemantics{category: javaSemanticHTTPClient, helper: objText + "." + method}
			}
		}
	}

	return javaCallSemantics{}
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

func isJavaHTTPMethod(m string) bool {
	switch m {
	case "getForObject", "getForEntity", "postForObject", "postForEntity",
		"put", "delete", "patch", "exchange", "execute",
		"get", "post", "send", "sendAsync":
		return true
	}
	return false
}
