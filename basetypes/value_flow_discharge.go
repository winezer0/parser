package basetypes

// RemoveValueFlowDiagnostic discharges one proven original operation without hiding unrelated or corrupt evidence.
func RemoveValueFlowDiagnostic(node *Node, proven StageDiagnostic) (bool, error) {
	items, err := ValueFlowDiagnostics(node)
	if err != nil || node == nil {
		return false, err
	}
	remaining := make([]StageDiagnostic, 0, len(items))
	identity := ValueFlowDiagnosticIdentity(&proven)
	changed := false
	for _, item := range items {
		if ValueFlowDiagnosticIdentity(&item) == identity {
			changed = true
			continue
		}
		remaining = append(remaining, item)
	}
	if !changed {
		return false, nil
	}
	node.Meta[MetaValueFlowDiagnostics] = remaining
	for _, item := range remaining {
		if item.Code == proven.Code {
			return true, nil
		}
	}
	codes := ValueFlowGapCodes(node)
	kept := make([]string, 0, len(codes))
	for _, code := range codes {
		if code != proven.Code {
			kept = append(kept, code)
		}
	}
	node.Meta[MetaValueFlowGaps] = kept
	return true, nil
}
