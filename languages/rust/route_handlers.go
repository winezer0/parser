package rust

import "github.com/winezer0/parser/basetypes"

// rustRouteHandlerName returns the callable name associated with a route attribute.
func rustRouteHandlerName(result *basetypes.ExtractionResult, callerID string) string {
	if result == nil {
		return ""
	}
	for _, node := range result.Nodes {
		if node != nil && node.ID == callerID {
			return node.Name
		}
	}
	return ""
}
