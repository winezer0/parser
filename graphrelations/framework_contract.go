package graphrelations

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// NormalizeFrameworkMetadata makes route and pub/sub metadata consumable across
// language-specific framework processors. It only normalizes metadata already
// emitted by a parser; it does not infer new framework facts.
func NormalizeFrameworkMetadata(result *basetypes.ExtractionResult) {
	if result == nil {
		return
	}
	for _, node := range result.Nodes {
		if node == nil || node.Meta == nil {
			continue
		}
		if node.Kind == basetypes.KindTable {
			normalizeTableMetadata(node.Meta)
		}
		if node.Kind == basetypes.KindColumn {
			normalizeColumnMetadata(node)
		}
		switch node.Meta[basetypes.MetaEventKind] {
		case basetypes.EventKindRoute:
			normalizeRouteMetadata(node.Meta)
		case basetypes.EventKindPubSub:
			if _, ok := node.Meta[basetypes.MetaTopic]; !ok {
				topic, _ := node.Meta[basetypes.MetaName].(string)
				if topic == "" {
					topic = node.Name
				}
				if topic != "" {
					node.Meta[basetypes.MetaTopic] = topic
				}
			}
			if _, ok := node.Meta[basetypes.MetaContractID]; !ok {
				if topic, _ := node.Meta[basetypes.MetaTopic].(string); topic != "" {
					method, _ := node.Meta[basetypes.MetaMethod].(string)
					if method == "" {
						method = "pub"
					}
					node.Meta[basetypes.MetaContractID] = BuildContractID("topic", method, topic)
				}
			}
		}
	}
}

func normalizeTableMetadata(meta map[string]any) {
	table, _ := meta[basetypes.MetaTable].(string)
	if table == "" {
		table, _ = meta[basetypes.MetaTableName].(string)
	}
	if table != "" {
		meta[basetypes.MetaTable] = table
		meta[basetypes.MetaTableName] = table
	}
}

func normalizeColumnMetadata(node *basetypes.Node) {
	meta := node.Meta
	column, _ := meta[basetypes.MetaColumn].(string)
	if column == "" {
		column, _ = meta[basetypes.MetaName].(string)
	}
	if column == "" {
		column = node.Name
	}
	if column != "" {
		meta[basetypes.MetaColumn] = column
	}
}

func normalizeRouteMetadata(meta map[string]any) {
	pathValue := stringMeta(meta, basetypes.MetaRoutePath)
	if pathValue == "" {
		pathValue = stringMeta(meta, basetypes.MetaPath)
	}
	method := stringMeta(meta, basetypes.MetaRouteMethod)
	if method == "" {
		method = stringMeta(meta, basetypes.MetaHTTPMethod)
	}
	method = strings.ToUpper(method)
	if pathValue != "" && method != "RPC" {
		canonical, params := NormalizeRoutePath(pathValue)
		meta[basetypes.MetaRoutePath] = canonical
		meta[basetypes.MetaPath] = canonical
		if len(params) > 0 && meta[basetypes.MetaPathParams] == nil {
			meta[basetypes.MetaPathParams] = params
		}
	} else if pathValue != "" {
		meta[basetypes.MetaRoutePath] = pathValue
	}

	if method != "" {
		meta[basetypes.MetaRouteMethod] = method
		meta[basetypes.MetaHTTPMethod] = method
	}
	if pathValue != "" && method != "" && method != "RPC" {
		canonical, _ := NormalizeRoutePath(pathValue)
		meta[basetypes.MetaContractID] = BuildContractID("http", method, canonical)
	}
	if handler, ok := meta[basetypes.MetaHandler].(string); ok && handler != "" && meta[basetypes.MetaRouteHandlers] == nil {
		meta[basetypes.MetaRouteHandlers] = []string{handler}
	}
}

func stringMeta(meta map[string]any, key string) string {
	value, _ := meta[key].(string)
	return strings.TrimSpace(value)
}
