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
			if role, _ := node.Meta[basetypes.MetaRole].(string); role == "" {
				node.Meta[basetypes.MetaRole] = basetypes.PubSubRoleUnknown
			}
			if topic, _ := node.Meta[basetypes.MetaTopic].(string); topic != "" {
				transport, _ := node.Meta[basetypes.MetaTransport].(string)
				namespace, _ := node.Meta[basetypes.MetaTopicNamespace].(string)
				node.Meta[basetypes.MetaTransport] = NormalizeTopicTransport(transport)
				node.Meta[basetypes.MetaTopic] = NormalizeTopicName(topic)
				node.Meta[basetypes.MetaContractID] = BuildTopicContractID(transport, namespace, topic)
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
	normalizeRouteParticipants(meta)
	pathValue := stringMeta(meta, basetypes.MetaPath)
	method := stringMeta(meta, basetypes.MetaHTTPMethod)
	method = strings.ToUpper(method)
	if pathValue != "" && method != "RPC" {
		canonical, params := NormalizeRoutePath(pathValue)
		meta[basetypes.MetaPath] = canonical
		if len(params) > 0 && meta[basetypes.MetaPathParams] == nil {
			meta[basetypes.MetaPathParams] = params
		}
	} else if pathValue != "" {
	}

	if method != "" {
		meta[basetypes.MetaHTTPMethod] = method
	}
	if pathValue != "" && method != "" && method != "RPC" {
		canonical, _ := NormalizeRoutePath(pathValue)
		meta[basetypes.MetaContractID] = BuildContractID("http", method, canonical)
	}
}

func stringMeta(meta map[string]any, key string) string {
	value, _ := meta[key].(string)
	return strings.TrimSpace(value)
}
