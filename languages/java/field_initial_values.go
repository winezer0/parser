package java

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	javaInitialValueName      = "$field_initializer"
	javaInitialValueFormat    = "%s.initial.%s"
	javaClassDeclaration      = "class_declaration"
	javaFieldDeclaration      = "field_declaration"
	javaVariableDeclarator    = "variable_declarator"
	javaInstanceInitializer   = "block"
	javaObjectCreation        = "object_creation_expression"
	javaCreationTypeField     = "type"
	javaClassBodyField        = "body"
	javaDeclarationNameField  = "name"
	javaDeclarationValueField = "value"
	javaInitialStringLiteral  = "string_literal"
	javaInitialTrue           = "true"
	javaInitialFalse          = "false"
	javaInitialNull           = "null_literal"
)

// initializeFieldLocations records proven literal/default values of a same-file class with an implicit constructor.
func (w *javaFlowWalker) initializeFieldLocations(target string, expression *sitter.Node) {
	class := w.initializedClass(expression)
	if class == nil {
		return
	}
	body := class.ChildByFieldName(javaClassBodyField)
	for index := 0; index < int(body.NamedChildCount()); index++ {
		declaration := body.NamedChild(index)
		if declaration.Type() == javaFieldDeclaration && !javasyntax.MethodIsStatic(declaration, w.src) {
			w.initializeFieldDeclaration(target, declaration)
		}
	}
}

// initializedClass selects the authoritative lexical type and rejects constructor or initializer effects.
func (w *javaFlowWalker) initializedClass(expression *sitter.Node) *sitter.Node {
	if expression == nil || expression.Type() != javaObjectCreation {
		return nil
	}
	arguments := expression.ChildByFieldName(operationArgumentsField)
	if expression.ChildByFieldName(javaClassBodyField) != nil || (arguments != nil && arguments.NamedChildCount() != 0) {
		return nil
	}
	typeNode := expression.ChildByFieldName(javaCreationTypeField)
	if typeNode == nil {
		return nil
	}
	selected := javaLexicalLookup(w.em.Result, typeNode, typeNode.Content(w.src), basetypes.LexicalNamespaceType)
	if selected.State != basetypes.LexicalBound || selected.Binding.Kind == basetypes.LexicalImport {
		return nil
	}
	root := expression
	for root.Parent() != nil {
		root = root.Parent()
	}
	site := javaBindingSite(root, selected.Binding.Declaration)
	if site == nil || site.Parent() == nil || site.Parent().Type() != javaClassDeclaration {
		return nil
	}
	class := site.Parent()
	body := class.ChildByFieldName(javaClassBodyField)
	if body == nil || javasyntax.ParentClass(class, w.src) != "" {
		return nil
	}
	for index := 0; index < int(body.NamedChildCount()); index++ {
		member := body.NamedChild(index)
		if member.Type() == operationCallableKind1 || member.Type() == javaInstanceInitializer {
			return nil
		}
		if member.Type() == javaFieldDeclaration && !javaLiteralFieldDeclaration(member) {
			return nil
		}
	}
	return class
}

// initializeFieldDeclaration seeds each field separately; dynamic initializers remain unknown.
func (w *javaFlowWalker) initializeFieldDeclaration(target string, declaration *sitter.Node) {
	for index := 0; index < int(declaration.NamedChildCount()); index++ {
		item := declaration.NamedChild(index)
		if item.Type() != javaVariableDeclarator || !javaKnownInitialValue(item.ChildByFieldName(javaDeclarationValueField)) {
			continue
		}
		name := item.ChildByFieldName(javaDeclarationNameField)
		if name != nil {
			w.initializeFieldValue(target, name)
		}
	}
}

// javaKnownInitialValue accepts only side-effect-free literals or the language's implicit zero value.
func javaKnownInitialValue(value *sitter.Node) bool {
	if value == nil {
		return true
	}
	switch value.Type() {
	case javaInitialStringLiteral, sourceAccessDecimalIntegerLiteral, javaInitialTrue, javaInitialFalse, javaInitialNull:
		return true
	}
	return false
}

// javaLiteralFieldDeclaration rejects initializer calls that could modify another instance field.
func javaLiteralFieldDeclaration(declaration *sitter.Node) bool {
	for index := 0; index < int(declaration.NamedChildCount()); index++ {
		item := declaration.NamedChild(index)
		if item.Type() == javaVariableDeclarator && !javaKnownInitialValue(item.ChildByFieldName(javaDeclarationValueField)) {
			return false
		}
	}
	return true
}

// initializeFieldValue anchors a constant definition to its declaration and allocation without sharing instances.
func (w *javaFlowWalker) initializeFieldValue(target string, name *sitter.Node) {
	object := w.locationValues().ObjectID(target)
	field := name.Content(w.src)
	binding := basetypes.ValueBinding{ObjectID: object, OwnerID: w.ownerID, Field: field, Access: basetypes.ValueAccessWrite}
	node := w.em.Node(tsemitter.NodeSpec{Kind: basetypes.KindLocal, Name: javaInitialValueName, OwnedByCurrentModule: true,
		QualName: fmt.Sprintf(javaInitialValueFormat, object, field), FilePath: w.em.FilePath, Language: basetypes.LanguageJava,
		StartLine: basetypes.SourceLineFromTreeSitterRow(name.StartPoint().Row), StartCol: basetypes.SourceColumnFromTreeSitterColumn(name.StartPoint().Column), Meta: binding.Metadata()})
	w.em.Result.AddNode(node)
	w.locationValues().State.Write(valueflow.Location{ObjectID: object, OwnerID: w.ownerID, Field: field}, []valueflow.Value{{ID: node.ID}}, false)
	w.locationValues().ReportBudget(tsemitter.LocationAccess{Node: name, OwnerID: w.ownerID})
}
