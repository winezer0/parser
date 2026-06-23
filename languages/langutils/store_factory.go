package langutils

import (
	"regexp"

	sitter "github.com/winezer0/parser/tsitter"
)

var jsStoreFactoryCallNames = map[string]bool{
	"create":             true,
	"createStore":        true,
	"configureStore":     true,
	"createSlice":        true,
	"defineStore":        true,
	"makeAutoObservable": true,
	"makeObservable":     true,
	"observable":         true,
}

var jsGetStateChainRE = regexp.MustCompile(`^(\w+)\.(?:getState|getStore|getActions|use)\(\)$`)

var jsDestructureGetStateRE = regexp.MustCompile(`(?:const|let|var)\s*\{([^}]*)\}\s*=\s*(\w+)\.(?:getState|getStore|getActions|use)\(\)`)

func JSStoreFactoryBinding(member *sitter.Node, src []byte) (binding, factory string, ok bool) {
	if member == nil {
		return "", "", false
	}
	saw := ""
	for cur := member.Parent(); cur != nil; cur = cur.Parent() {
		switch cur.Type() {
		case "call_expression":
			if fn := cur.ChildByFieldName("function"); fn != nil {
				if name := JSCalleeLastName(fn, src); jsStoreFactoryCallNames[name] {
					saw = name
				}
			}
		case "variable_declarator":
			if saw == "" {
				return "", "", false
			}
			if name := cur.ChildByFieldName("name"); name != nil && name.Type() == "identifier" {
				return name.Content(src), saw, true
			}
			return "", "", false
		case "program", "class_body":
			return "", "", false
		}
	}
	return "", "", false
}

func JSCalleeLastName(fn *sitter.Node, src []byte) string {
	if fn == nil {
		return ""
	}
	switch fn.Type() {
	case "identifier":
		return fn.Content(src)
	case "member_expression":
		if p := fn.ChildByFieldName("property"); p != nil {
			return p.Content(src)
		}
	}
	return ""
}

var jsStoreOptionKeys = map[string]bool{
	"actions":  true,
	"reducers": true,
	"methods":  true,
}

func JSIsStoreOptionKey(owner string) bool { return jsStoreOptionKeys[owner] }

func JSParseGetStateChain(receiver string) (binding string, ok bool) {
	m := jsGetStateChainRE.FindStringSubmatch(receiver)
	if m == nil {
		return "", false
	}
	return m[1], true
}
