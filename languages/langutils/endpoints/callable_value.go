package endpoints

import "github.com/winezer0/parser/basetypes"

// CallableValueAt returns the existing canonical callable at an exact syntax position.
func CallableValueAt(result *basetypes.ExtractionResult, file string, at basetypes.LexicalPosition) []string {
	if result == nil || at.Line <= 0 || at.Column <= 0 {
		return nil
	}
	var target string
	closure := false
	for _, node := range result.Nodes {
		if node == nil || node.FilePath != file || node.StartLine != at.Line || node.StartCol != at.Column {
			continue
		}
		if node.Kind != basetypes.KindClosure && node.Kind != basetypes.KindFunction {
			continue
		}
		if closure && node.Kind != basetypes.KindClosure {
			continue
		}
		if !closure && node.Kind == basetypes.KindClosure {
			target, closure = "", true
		}
		id := node.ID
		if canonical, _ := node.Meta[basetypes.MetaCanonicalCallableID].(string); canonical != "" {
			id = canonical
		}
		if target != "" && target != id {
			return nil
		}
		target = id
	}
	if target == "" {
		return nil
	}
	return []string{target}
}
