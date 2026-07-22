package python

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// Semantic classification constants for Python HTTP handler bodies, kept consistent with Go http_semantics.go.
const (
	pySemanticFormValue      = "form_value"
	pySemanticPathValue      = "path_value"
	pySemanticHeaderValue    = "header_value"
	pySemanticQueryGet       = "query_get"
	pySemanticRequestBinding = "request_binding"
	pySemanticResponseEncode = "response_encode"
	pySemanticStatusWrite    = "status_write"
	pySemanticHTTPClient     = "http_client"
)

// pyCallSemantics stores the semantic classification result of a Python call.
type pyCallSemantics struct {
	category string
	helper   string
	queryKey string
}

// classifyPythonCall analyzes a Python call node and returns the HTTP handler body semantic classification.
func classifyPythonCall(fn *sitter.Node, src []byte) pyCallSemantics {
	if fn == nil {
		return pyCallSemantics{}
	}
	switch fn.Type() {
	case "attribute":
		return classifyPythonAttrCall(fn, src)
	case "identifier":
		name := fn.Content(src)
		return classifyPythonIdentCall(name)
	}
	return pyCallSemantics{}
}

func classifyPythonAttrCall(fn *sitter.Node, src []byte) pyCallSemantics {
	obj := fn.ChildByFieldName("object")
	attr := fn.ChildByFieldName("attribute")
	if obj == nil || attr == nil {
		return pyCallSemantics{}
	}
	objText := strings.TrimSpace(obj.Content(src))
	method := strings.TrimSpace(attr.Content(src))

	// Flask request: request.args.get('key'), request.form['key'], request.get_json()
	if strings.HasPrefix(objText, "request") || objText == "req" {
		switch method {
		case "get_json", "json":
			return pyCallSemantics{category: pySemanticRequestBinding, helper: "request." + method}
		case "get":
			if strings.Contains(objText, "args") {
				return pyCallSemantics{category: pySemanticQueryGet, helper: "request.args.get"}
			}
			if strings.Contains(objText, "form") {
				return pyCallSemantics{category: pySemanticFormValue, helper: "request.form.get"}
			}
			if strings.Contains(objText, "headers") {
				return pyCallSemantics{category: pySemanticHeaderValue, helper: "request.headers.get"}
			}
		case "args", "form", "headers", "query":
			return pyCallSemantics{category: pySemanticQueryGet, helper: "request." + method}
		}
	}

	// FastAPI: response.xxx, depends on
	if strings.Contains(objText, "response") || objText == "resp" {
		return pyCallSemantics{category: pySemanticResponseEncode, helper: objText + "." + method}
	}

	// jsonify / json.dumps / jsonify response
	if objText == "json" && (method == "dumps" || method == "dump") {
		return pyCallSemantics{category: pySemanticResponseEncode, helper: "json." + method}
	}

	// Any attribute ending in .get with string arg → query read
	if method == "get" {
		return pyCallSemantics{category: pySemanticQueryGet, helper: objText + ".get"}
	}

	// Consumer HTTP client: requests.get(url), httpx.post(url), urllib.request.urlopen(url)
	if isPyHTTPMethod(method) {
		if strings.HasPrefix(objText, "requests") || strings.HasPrefix(objText, "httpx") ||
			strings.Contains(objText, "urllib") || strings.Contains(objText, "http.client") ||
			strings.Contains(objText, "aiohttp") || objText == "session" {
			return pyCallSemantics{category: pySemanticHTTPClient, helper: objText + "." + method}
		}
	}

	return pyCallSemantics{}
}

func isPyHTTPMethod(m string) bool {
	switch m {
	case "get", "post", "put", "delete", "patch", "head", "options", "request", "urlopen":
		return true
	}
	return false
}

func classifyPythonIdentCall(name string) pyCallSemantics {
	switch name {
	case "jsonify", "make_response", "Response":
		return pyCallSemantics{category: pySemanticResponseEncode, helper: name}
	case "abort":
		return pyCallSemantics{category: pySemanticStatusWrite, helper: "abort"}
	}
	return pyCallSemantics{}
}
