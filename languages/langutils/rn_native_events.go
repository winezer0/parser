package langutils

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
)

const RNNativeEventTransport = "rn_native_event"

var (
	rnObjCSendEventRe  = regexp.MustCompile(`sendEventWithName:\s*@"([^"]+)"`)
	rnSwiftSendEventRe = regexp.MustCompile(`sendEvent\s*\(\s*withName:\s*"([^"]+)"`)
)

type RNNativeEvent struct {
	Name     string
	Line     int
	Language string
}

func MineRNNativeEmitsObjC(src []byte, callerLookup func(line int) string, filePath string, result *basetypes.ExtractionResult) {
	mineRNNativeEmits(src, rnObjCSendEventRe, callerLookup, filePath, "objc", result)
}

func MineRNNativeEmitsSwift(src []byte, callerLookup func(line int) string, filePath string, result *basetypes.ExtractionResult) {
	mineRNNativeEmits(src, rnSwiftSendEventRe, callerLookup, filePath, "swift", result)
}

func mineRNNativeEmits(src []byte, re *regexp.Regexp, callerLookup func(line int) string, filePath, language string, result *basetypes.ExtractionResult) {
	matches := re.FindAllSubmatchIndex(src, -1)
	if len(matches) == 0 {
		return
	}
	for _, m := range matches {
		name := string(src[m[2]:m[3]])
		if name == "" {
			continue
		}
		line := LineAt(src, m[0])
		caller := callerLookup(line)
		if caller == "" {
			continue
		}
		eventID := string(basetypes.MakeToNodeEVENT("rn_native", name).ToNodeID())
		eventNode := &basetypes.Node{
			ID:       basetypes.NodeString(eventID),
			Kind:     basetypes.KindEvent,
			Name:     name,
			FilePath: filePath,
			Language: language,
			Meta: map[string]any{
				basetypes.MetaEventKind: "pubsub",
				basetypes.MetaTransport: RNNativeEventTransport,
				basetypes.MetaName:      name,
			},
		}
		// Deduplicate event node by ID
		var exists bool
		for _, n := range result.Nodes {
			if n.ID == eventNode.ID {
				exists = true
				break
			}
		}
		if !exists {
			result.Nodes = append(result.Nodes, eventNode)
		}
		result.Edges = append(result.Edges, &basetypes.Edge{
			From:       basetypes.NodeString(caller),
			To:         eventNode.ID,
			Kind:       basetypes.EdgeListensOn,
			SourceFile: filePath,
			Line:       line,
			Origin:     basetypes.OriginASTInferred,
			Meta: map[string]any{
				basetypes.MetaMethod:    "sendEventWithName",
				basetypes.MetaTransport: RNNativeEventTransport,
			},
		})
	}
}
