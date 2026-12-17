package basetypes

import (
	"encoding/json"
	"sort"
	"strconv"
)

const valueFlowDiagnosticIdentitySeparator = "\x00"

// ValueFlowDiagnosticIdentity distinguishes original losses independently of how many query nodes observe them.
func ValueFlowDiagnosticIdentity(diagnostic *StageDiagnostic) string {
	if diagnostic == nil {
		return ""
	}
	return diagnostic.Code + valueFlowDiagnosticIdentitySeparator + diagnostic.FilePath + valueFlowDiagnosticIdentitySeparator +
		diagnostic.Symbol + valueFlowDiagnosticIdentitySeparator + diagnostic.NodeID + valueFlowDiagnosticIdentitySeparator +
		strconv.Itoa(diagnostic.Line) + valueFlowDiagnosticIdentitySeparator + strconv.Itoa(diagnostic.Column)
}

// PersistValueFlowCompleteness retains parser losses on graph nodes for storage and overlays.
func PersistValueFlowCompleteness(result *ExtractionResult) {
	if result == nil {
		return
	}
	var pending []StageDiagnostic
	seen := make(map[StageDiagnostic]bool)
	owners := make(map[string]*Node)
	for _, diagnostic := range result.Quality.Diagnostics {
		if diagnostic.Code != GapValueBindingBudget && diagnostic.Code != GapValueDefinitionMissing && diagnostic.Code != GapOpaqueValueFlow {
			continue
		}
		if seen[diagnostic] {
			continue
		}
		seen[diagnostic] = true
		pending = append(pending, diagnostic)
		if _, exists := owners[diagnostic.Symbol]; !exists {
			owners[diagnostic.Symbol] = result.NodeByID(diagnostic.Symbol)
		}
	}
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		var applicable []StageDiagnostic
		for _, diagnostic := range pending {
			if valueDiagnosticApplies(node, owners[diagnostic.Symbol], diagnostic) {
				applicable = append(applicable, diagnostic)
			}
		}
		if len(applicable) > 0 {
			if node.Meta[MetaValueFlowDiagnostics] == nil && node.Meta[MetaValueFlowGaps] == nil {
				initializeValueDiagnostics(node, applicable)
			} else {
				persistValueDiagnostics(node, applicable)
			}
		}
	}
}

// initializeValueDiagnostics copies already unique evidence into an unannotated node.
func initializeValueDiagnostics(node *Node, diagnostics []StageDiagnostic) {
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	node.Meta[MetaValueFlowDiagnostics] = append([]StageDiagnostic(nil), diagnostics...)
	var codes []string
	for _, diagnostic := range diagnostics {
		found := false
		for _, code := range codes {
			found = found || code == diagnostic.Code
		}
		if !found {
			codes = append(codes, diagnostic.Code)
		}
	}
	sort.Strings(codes)
	node.Meta[MetaValueFlowGaps] = codes
}

// AddValueFlowDiagnostic appends original evidence without discarding serialized or corrupt metadata.
func AddValueFlowDiagnostic(node *Node, diagnostic StageDiagnostic) error {
	if node == nil {
		return nil
	}
	items, err := ValueFlowDiagnostics(node)
	if err != nil {
		return err
	}
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	node.Meta[MetaValueFlowDiagnostics] = items
	persistValueDiagnostic(node, diagnostic)
	return nil
}

// valueDiagnosticApplies keeps a whole callable conservative, falling back to the file when ownership is unavailable.
func valueDiagnosticApplies(node, owner *Node, diagnostic StageDiagnostic) bool {
	// File-less synthetic catalog declarations are shared across file batches.
	// A file/callable fallback must not attach file-local losses to an identity
	// written by unrelated files; retain only evidence that names this node.
	if node.FilePath == "" && node.DeclarationOrigin == DeclarationSynthetic &&
		(node.SystemLayer == SystemLayerBuiltin || node.SystemLayer == SystemLayerStdlib) {
		return node.ID != "" && (diagnostic.NodeID == node.ID || diagnostic.Symbol == node.ID)
	}
	if owner == nil || !IsCallableNodeKind(owner.Kind) || owner.FilePath == "" {
		return true
	}
	if owner.StartLine <= 0 || owner.EndLine < owner.StartLine {
		return true
	}
	if node.ID == owner.ID || node.Meta[MetaCallerCallable] == owner.ID {
		return true
	}
	if node.FilePath != owner.FilePath || owner.StartLine <= 0 || owner.EndLine < owner.StartLine {
		return false
	}
	if node.StartLine < owner.StartLine || node.StartLine > owner.EndLine {
		return false
	}
	if node.StartLine == owner.StartLine && owner.StartCol > 0 && node.StartCol < owner.StartCol {
		return false
	}
	return node.StartLine != owner.EndLine || owner.EndCol == 0 || node.StartCol <= owner.EndCol
}

// persistValueDiagnostic preserves original positions and identity rather than attributing a loss to every visited node.
func persistValueDiagnostic(node *Node, diagnostic StageDiagnostic) {
	persistValueDiagnostics(node, []StageDiagnostic{diagnostic})
}

// persistValueDiagnostics batches independent evidence without retaining caller-owned slices.
func persistValueDiagnostics(node *Node, diagnostics []StageDiagnostic) {
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	items, _ := node.Meta[MetaValueFlowDiagnostics].([]StageDiagnostic)
	if set, ok := node.Meta[MetaValueFlowDiagnostics].(*valueFlowDiagnosticSet); ok && set != nil {
		items = set.items
	}
	seen := make(map[StageDiagnostic]bool, len(items)+len(diagnostics))
	for _, item := range items {
		seen[item] = true
	}
	codes := ValueFlowGapCodes(node)
	knownCodes := make(map[string]bool, len(codes))
	for _, code := range codes {
		knownCodes[code] = true
	}
	var added []StageDiagnostic
	changedCodes := false
	for _, diagnostic := range diagnostics {
		if !seen[diagnostic] {
			seen[diagnostic] = true
			added = append(added, diagnostic)
		}
		if !knownCodes[diagnostic.Code] {
			knownCodes[diagnostic.Code] = true
			codes = append(codes, diagnostic.Code)
			changedCodes = true
		}
	}
	if len(added) > 0 {
		node.Meta[MetaValueFlowDiagnostics] = append(append([]StageDiagnostic(nil), items...), added...)
	}
	if changedCodes {
		sort.Strings(codes)
		node.Meta[MetaValueFlowGaps] = codes
	}
}

// ValueFlowDiagnostics decodes persisted source diagnostics and reports corrupt metadata instead of hiding losses.
func ValueFlowDiagnostics(node *Node) ([]StageDiagnostic, error) {
	if node == nil || node.Meta[MetaValueFlowDiagnostics] == nil {
		return nil, nil
	}
	if items, ok := node.Meta[MetaValueFlowDiagnostics].([]StageDiagnostic); ok {
		return append([]StageDiagnostic(nil), items...), nil
	}
	if set, ok := node.Meta[MetaValueFlowDiagnostics].(*valueFlowDiagnosticSet); ok {
		if set == nil {
			return nil, nil
		}
		return append([]StageDiagnostic(nil), set.items...), nil
	}
	encoded, err := json.Marshal(node.Meta[MetaValueFlowDiagnostics])
	if err != nil {
		return nil, err
	}
	var items []StageDiagnostic
	if err := json.Unmarshal(encoded, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// rewriteValueFlowDiagnostics rewrites structured ownership only when decoding succeeds; corrupt evidence remains visible to readers.
func rewriteValueFlowDiagnostics(meta map[string]any, rewrite func(string) string) {
	items, err := ValueFlowDiagnostics(&Node{Meta: meta})
	if err != nil || len(items) == 0 {
		return
	}
	for index := range items {
		if items[index].Symbol != "" {
			items[index].Symbol = rewrite(items[index].Symbol)
		}
		if items[index].NodeID != "" {
			items[index].NodeID = rewrite(items[index].NodeID)
		}
	}
	meta[MetaValueFlowDiagnostics] = items
}

// ValueFlowGapCodes decodes both in-memory and JSON-persisted completeness metadata.
func ValueFlowGapCodes(node *Node) []string {
	if node == nil {
		return nil
	}
	switch values := node.Meta[MetaValueFlowGaps].(type) {
	case []string:
		return append([]string(nil), values...)
	case []any:
		codes := make([]string, 0, len(values))
		for _, value := range values {
			if code, ok := value.(string); ok && code != "" {
				codes = append(codes, code)
			}
		}
		return codes
	}
	return nil
}
