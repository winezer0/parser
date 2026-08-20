package java

import (
	"strings"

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
func classifyJavaCall(fn *sitter.Node, src []byte) javaCallSemantics {
	if fn == nil {
		return javaCallSemantics{}
	}
	switch fn.Type() {
	case "method_invocation":
		return classifyJavaMethodCall(fn, src)
	case "identifier":
		return classifyJavaIdentCall(fn, src)
	}
	return javaCallSemantics{}
}

func classifyJavaMethodCall(fn *sitter.Node, src []byte) javaCallSemantics {
	obj := fn.ChildByFieldName("object")
	nameNode := fn.ChildByFieldName("name")
	if nameNode == nil {
		return javaCallSemantics{}
	}
	method := nameNode.Content(src)

	// request.getParameter("key") / request.getHeader("X")
	if obj != nil {
		objText := strings.TrimSpace(obj.Content(src))
		if strings.Contains(strings.ToLower(objText), "request") {
			switch method {
			case "getParameter", "getQueryString":
				return javaCallSemantics{category: javaSemanticQueryGet, helper: objText + "." + method}
			case "getHeader":
				return javaCallSemantics{category: javaSemanticQueryGet, helper: objText + "." + method}
			case "getBody", "getInputStream":
				return javaCallSemantics{category: javaSemanticRequestBinding, helper: objText + "." + method}
			}
		}
		if strings.Contains(strings.ToLower(objText), "response") || objText == "resp" {
			switch method {
			case "getWriter", "getOutputStream", "setStatus", "sendError":
				return javaCallSemantics{category: javaSemanticResponseEncode, helper: objText + "." + method}
			}
		}
		if strings.Contains(strings.ToLower(objText), "pathvariable") ||
			strings.Contains(strings.ToLower(objText), "requestparam") {
			return javaCallSemantics{category: javaSemanticQueryGet, helper: method}
		}
	}

	// ResponseEntity builder methods
	if method == "ok" || method == "status" || method == "body" {
		return javaCallSemantics{category: javaSemanticResponseEncode, helper: "ResponseEntity." + method}
	}
	if method == "setStatus" {
		return javaCallSemantics{category: javaSemanticStatusWrite, helper: method}
	}

	// Consumer HTTP client: RestTemplate.getForObject, WebClient.get, HttpClient.send
	if isJavaHTTPMethod(method) {
		if obj != nil {
			objText := strings.TrimSpace(obj.Content(src))
			if strings.Contains(strings.ToLower(objText), "resttemplate") ||
				strings.Contains(strings.ToLower(objText), "webclient") ||
				strings.Contains(strings.ToLower(objText), "httpclient") ||
				strings.Contains(strings.ToLower(objText), "closeablehttp") {
				return javaCallSemantics{category: javaSemanticHTTPClient, helper: objText + "." + method}
			}
		}
	}

	return javaCallSemantics{}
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

func classifyJavaIdentCall(fn *sitter.Node, src []byte) javaCallSemantics {
	name := fn.Content(src)
	if name == "ok" || name == "status" {
		return javaCallSemantics{category: javaSemanticResponseEncode, helper: name}
	}
	return javaCallSemantics{}
}
