package csharp

import sitter "github.com/winezer0/parser/tsitter"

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
func classifyCSharpCall(fn *sitter.Node, src []byte, receiverType string) csCallSemantics {
	if fn == nil {
		return csCallSemantics{}
	}
	switch fn.Type() {
	case "member_access_expression":
		return classifyCSharpMemberCall(fn, src, receiverType)
	case "identifier":
		return classifyCSharpIdentCall(fn, src, receiverType)
	}
	return csCallSemantics{}
}

func classifyCSharpMemberCall(fn *sitter.Node, src []byte, receiverType string) csCallSemantics {
	nameNode := fn.ChildByFieldName("name")
	if nameNode == nil {
		return csCallSemantics{}
	}
	method := nameNode.Content(src)

	// HttpRequest.Query["key"] / Request.Form["key"] / Request.Headers["X"]
	if normalizeCSharpTypeName(receiverType) == "HttpRequest" || receiverType == "Request" {
		switch method {
		case "Query", "Form", "Headers", "RouteValues":
			return csCallSemantics{category: csSemanticQueryGet, helper: method}
		}
	}

	receiver := normalizeCSharpTypeName(receiverType)
	// Only known response receivers establish response semantics.
	switch method {
	case "WriteAsync":
		if receiver == "HttpResponse" || receiver == "Response" {
			return csCallSemantics{category: csSemanticResponseEncode, helper: method}
		}
	case "Ok", "Json", "Content", "StatusCode":
		if receiver == "ControllerBase" || receiver == "Controller" {
			return csCallSemantics{category: csSemanticResponseEncode, helper: method}
		}
	case "Bind", "BindAsync", "TryParse":
		if receiver == "ModelBinder" || receiver == "IModelBinder" {
			return csCallSemantics{category: csSemanticRequestBinding, helper: method}
		}
	// Consumer HTTP client: HttpClient.GetAsync(url), WebRequest.Create(url)
	case "GetAsync", "PostAsync", "PutAsync", "DeleteAsync", "SendAsync", "GetStringAsync",
		"Create", "GetResponse":
		switch normalizeCSharpTypeName(receiverType) {
		case "HttpClient", "WebRequest", "HttpWebRequest":
			return csCallSemantics{category: csSemanticHTTPClient, helper: method}
		}
	}

	return csCallSemantics{}
}

func classifyCSharpIdentCall(fn *sitter.Node, src []byte, receiverType string) csCallSemantics {
	receiver := normalizeCSharpTypeName(receiverType)
	if receiver != "ControllerBase" && receiver != "Controller" {
		return csCallSemantics{}
	}
	name := fn.Content(src)
	switch name {
	case "Ok", "Json", "Content", "BadRequest", "NotFound", "StatusCode":
		return csCallSemantics{category: csSemanticResponseEncode, helper: name}
	}
	return csCallSemantics{}
}
