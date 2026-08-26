package typescript

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// typeEnv type environment
type typeEnv = map[string]string

// deferredCall a function call deferred for processing
type deferredCall struct {
	name      string
	method    string
	key       string
	receiver  string
	line      int
	isMember  bool
	isDynamic bool
	isNew     bool
	expr      *sitter.Node
	argCount  *basetypes.ArityRange
}

// deferredVar a variable declaration deferred for processing
type deferredVar struct {
	name    string
	defNode *sitter.Node
	startLn int
	endLn   int
}

// classCarry class carrying information
type classCarry struct {
	node *sitter.Node
	id   string
	name string
}
