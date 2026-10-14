package java

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

type javaDeferredCall struct {
	name              string
	receiver          string
	line              int
	isSelector        bool
	returnUsage       string
	tempStartWorkflow string
	tempSignalKind    string
	tempSignalName    string
	callNode          *sitter.Node
	argCount          *basetypes.ArityRange
}

type javaDeferredFieldAccess struct {
	receiver string
	field    string
	line     int
	faNode   *sitter.Node
}

func (d *javaDeferredFieldAccess) isWrite() bool {
	if d.faNode == nil {
		return false
	}
	p := d.faNode.Parent()
	if p == nil {
		return false
	}
	if p.Type() == "assignment_expression" {
		if left := p.ChildByFieldName("left"); left != nil && left.Id() == d.faNode.Id() {
			return true
		}
	}
	if p.Type() == "update_expression" {
		return true
	}
	return false
}

// isRead reports plain reads and read-modify-write field accesses.
func (d *javaDeferredFieldAccess) isRead() bool {
	if !d.isWrite() {
		return true
	}
	parent := d.faNode.Parent()
	if parent.Type() == "update_expression" {
		return true
	}
	operator := parent.ChildByFieldName("operator")
	if operator == nil && parent.ChildCount() > 1 {
		operator = parent.Child(1)
	}
	return operator != nil && operator.Type() != "="
}

type javaDeferredVar struct {
	name     string
	explicit string
	defNode  *sitter.Node
	isLocal  bool
}

type typeEnv = map[string]string

// funcRange is the shared read-only function range index.
type funcRange = basetypes.FuncRangeIndex
