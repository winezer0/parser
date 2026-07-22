package csharp

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

const (
	csSemanticQueryGet       = "query_get"
	csSemanticPathValue      = "path_value"
	csSemanticRequestBinding = "request_binding"
	csSemanticResponseEncode = "response_encode"
	csSemanticHTTPClient     = "http_client"
)

type csCallSemantics struct {
	category string
	helper   string
}

// classifyCSharpCall analyzes C# call nodes and returns HTTP handler body semantic classification
func classifyCSharpCall(fn *sitter.Node, src []byte) csCallSemantics {
	if fn == nil {
		return csCallSemantics{}
	}
	switch fn.Type() {
	case "member_access_expression":
		return classifyCSharpMemberCall(fn, src)
	case "identifier":
		return classifyCSharpIdentCall(fn, src)
	}
	return csCallSemantics{}
}

func classifyCSharpMemberCall(fn *sitter.Node, src []byte) csCallSemantics {
	nameNode := fn.ChildByFieldName("name")
	if nameNode == nil {
		return csCallSemantics{}
	}
	method := nameNode.Content(src)

	// HttpRequest.Query["key"] / Request.Form["key"] / Request.Headers["X"]
	if strings.Contains(method, "Query") || strings.Contains(method, "Form") ||
		strings.Contains(method, "Headers") || strings.Contains(method, "RouteValues") {
		return csCallSemantics{category: csSemanticQueryGet, helper: method}
	}

	// Response.WriteAsync / Ok() / Json()
	switch method {
	case "WriteAsync", "Ok", "Json", "Content", "StatusCode":
		return csCallSemantics{category: csSemanticResponseEncode, helper: method}
	case "Bind", "BindAsync", "TryParse":
		return csCallSemantics{category: csSemanticRequestBinding, helper: method}
	// Consumer HTTP client: HttpClient.GetAsync(url), WebRequest.Create(url)
	case "GetAsync", "PostAsync", "PutAsync", "DeleteAsync", "SendAsync", "GetStringAsync",
		"Create", "GetResponse":
		return csCallSemantics{category: csSemanticHTTPClient, helper: method}
	}

	return csCallSemantics{}
}

func classifyCSharpIdentCall(fn *sitter.Node, src []byte) csCallSemantics {
	name := fn.Content(src)
	switch name {
	case "Ok", "Json", "Content", "BadRequest", "NotFound", "StatusCode":
		return csCallSemantics{category: csSemanticResponseEncode, helper: name}
	}
	return csCallSemantics{}
}
