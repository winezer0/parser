package golang

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const goZeroValueName = "$zero_value"

// initializeDeclaredZero records only fields of a lexically proven local struct declaration.
func (w *goFlowWalker) initializeDeclaredZero(object string, typeNode, declaration *sitter.Node) {
	structure := w.localStructType(typeNode)
	if structure == nil {
		return
	}
	w.memoryState()
	w.objects[object] = goObjectBinding{id: object}
	w.initializeZeroFields(object, structure, declaration)
}

// initializeZeroFields seeds real zero definitions before subsequent strong or conditional writes.
// Nested fields remain unknown until ancestor replacement has an explicit storage model.
func (w *goFlowWalker) initializeZeroFields(object string, structure, declaration *sitter.Node) {
	w.initializeZeroFieldsExcept(object, structure, declaration, nil)
}

// initializeZeroFieldsExcept seeds proven zero fields except fields explicitly supplied by a literal.
func (w *goFlowWalker) initializeZeroFieldsExcept(object string, structure, declaration *sitter.Node, excluded map[string]bool) {
	fields := goStructDeclarationFieldList(structure)
	if fields == nil {
		return
	}
	for i := 0; i < int(fields.NamedChildCount()); i++ {
		field := parseGoStructFieldDecl(fields.NamedChild(i), w.src)
		for _, name := range field.nameNodes {
			fieldName := name.Content(w.src)
			if fieldName == "_" || excluded[fieldName] {
				continue
			}
			path := fieldName
			location := valueflow.Location{ObjectID: object, OwnerID: w.ownerID, Field: path}
			binding := basetypes.ValueBinding{ObjectID: object, OwnerID: w.ownerID, Field: path, Access: basetypes.ValueAccessWrite}
			meta := binding.Metadata()
			meta[basetypes.MetaValueZeroInitialized] = true
			node := w.em.Node(tsemitter.NodeSpec{Kind: basetypes.KindLocal, Name: goZeroValueName,
				QualName: fmt.Sprintf("%s.%s.%s", object, goZeroValueName, path), OwnedByCurrentModule: true,
				FilePath: w.filePath, Language: basetypes.LanguageGo,
				StartLine: basetypes.SourceLineFromTreeSitterRow(declaration.StartPoint().Row),
				StartCol:  basetypes.SourceColumnFromTreeSitterColumn(declaration.StartPoint().Column), Meta: meta})
			w.em.Result.AddNode(node)
			w.memory.Write(location, []valueflow.Value{{ID: node.ID}}, false)
			if w.memory.Truncated() {
				w.reportMemoryBudget(declaration)
				return
			}
		}
	}
	w.reportMemoryBudget(declaration)
}

// localStructType reuses lexical identity without guessing aliases or crossing file boundaries.
func (w *goFlowWalker) localStructType(typeNode *sitter.Node) *sitter.Node {
	if typeNode == nil {
		return nil
	}
	if typeNode.Type() == "struct_type" {
		return typeNode
	}
	if typeNode.Type() != "type_identifier" || w.em.Result.LexicalIndex == nil {
		return nil
	}
	point := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(typeNode.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(typeNode.StartPoint().Column)}
	selected := w.em.Result.LexicalIndex.Lookup(typeNode.Content(w.src), point)
	if selected.State != basetypes.LexicalBound || selected.Binding.Kind != basetypes.LexicalType {
		return nil
	}
	for scope := typeNode.Parent(); scope != nil; scope = scope.Parent() {
		if scope.Type() != "statement_list" && scope.Type() != "source_file" {
			continue
		}
		for i := int(scope.NamedChildCount()) - 1; i >= 0; i-- {
			declaration := scope.NamedChild(i)
			if declaration.Type() != "type_declaration" {
				continue
			}
			for j := 0; j < int(declaration.NamedChildCount()); j++ {
				spec := declaration.NamedChild(j)
				declaredName := spec.ChildByFieldName("name")
				if declaredName == nil || basetypes.SourceLineFromTreeSitterRow(declaredName.StartPoint().Row) != selected.Binding.Declaration.Line || basetypes.SourceColumnFromTreeSitterColumn(declaredName.StartPoint().Column) != selected.Binding.Declaration.Column {
					continue
				}
				body := spec.ChildByFieldName("type")
				if spec.Type() == "type_spec" && spec.ChildByFieldName("type_parameters") == nil && body != nil && body.Type() == "struct_type" {
					return body
				}
				return nil
			}
		}
	}
	return nil
}
