package typescript

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// TypeScript HTTP handler body semantic classification constants
const (
	tsSemanticQueryGet       = "query_get"
	tsSemanticHeaderValue    = "header_value"
	tsSemanticRequestBinding = "request_binding"
	tsSemanticResponseEncode = "response_encode"
	tsSemanticStatusWrite    = "status_write"
	tsSemanticHTTPClient     = "http_client"
)

// tsCallSemantics holds TS call semantic classification
type tsCallSemantics struct {
	category string
	helper   string
}

// classifyTSCall analyzes a TypeScript call node
func classifyTSCall(fn *sitter.Node, src []byte) tsCallSemantics {
	if fn == nil {
		return tsCallSemantics{}
	}
	switch fn.Type() {
	case "member_expression":
		return classifyTSMemberCall(fn, src)
	case "identifier":
		return classifyTSIdentCall(fn, src)
	}
	return tsCallSemantics{}
}

func classifyTSMemberCall(fn *sitter.Node, src []byte) tsCallSemantics {
	prop := fn.ChildByFieldName("property")
	if prop == nil {
		return tsCallSemantics{}
	}
	method := prop.Content(src)
	obj := fn.ChildByFieldName("object")

	// req.query.x / req.params.y / req.headers.z
	if obj != nil {
		objText := strings.TrimSpace(obj.Content(src))
		switch {
		case strings.HasPrefix(objText, "req.") || objText == "req":
			switch method {
			case "json", "body":
				return tsCallSemantics{category: tsSemanticRequestBinding, helper: objText + "." + method}
			case "query", "params", "param":
				return tsCallSemantics{category: tsSemanticQueryGet, helper: objText + "." + method}
			}
		case strings.Contains(objText, "query") || strings.Contains(objText, "param"):
			return tsCallSemantics{category: tsSemanticQueryGet, helper: objText + "." + method}
		case strings.Contains(objText, "header"):
			return tsCallSemantics{category: tsSemanticHeaderValue, helper: objText + "." + method}
		}
	}

	// res.json(xxx) / res.send(xxx) / res.status(200).json(xxx)
	switch method {
	case "json", "send":
		if obj != nil {
			objText := strings.TrimSpace(obj.Content(src))
			if objText == "res" || objText == "response" || strings.Contains(objText, "res.") {
				return tsCallSemantics{category: tsSemanticResponseEncode, helper: "res." + method}
			}
		}
	case "status":
		return tsCallSemantics{category: tsSemanticStatusWrite, helper: "res.status"}
	// Consumer HTTP client: axios.get(url), fetch(url), got.get(url)
	case "get", "post", "put", "delete", "patch":
		if obj != nil {
			objText := strings.TrimSpace(obj.Content(src))
			if objText == "axios" || strings.Contains(objText, "axios") ||
				objText == "got" || objText == "fetch" || strings.HasPrefix(objText, "httpClient") ||
				strings.Contains(objText, "request") || strings.Contains(objText, "api") {
				return tsCallSemantics{category: tsSemanticHTTPClient, helper: objText + "." + method}
			}
		}
	}

	return tsCallSemantics{}
}

func classifyTSIdentCall(fn *sitter.Node, src []byte) tsCallSemantics {
	name := fn.Content(src)
	switch name {
	case "fetch", "axios", "got":
		return tsCallSemantics{category: tsSemanticHTTPClient, helper: name}
	}
	return tsCallSemantics{}
}
