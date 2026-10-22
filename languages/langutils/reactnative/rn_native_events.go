package reactnative

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/srcutils"
	"github.com/winezer0/parser/tsemitter"
)

// RNNativeEventTransport identifies the React Native native event transport type.
const RNNativeEventTransport = "rn_native_event"

var (
	rnObjCSendEventRe  = regexp.MustCompile(`sendEventWithName:\s*@"([^"]+)"`)
	rnSwiftSendEventRe = regexp.MustCompile(`sendEvent\s*\(\s*withName:\s*"([^"]+)"`)
)

// RNNativeEvent describes a React Native native event.
type RNNativeEvent struct {
	Name     string
	Line     int
	Language string
}

// MineRNNativeEmitsObjC extracts React Native native event emissions from Objective-C source code.
func MineRNNativeEmitsObjC(src []byte, callerLookup func(line int) string, em *tsemitter.NodeEmitter) {
	mineRNNativeEmits(src, rnObjCSendEventRe, callerLookup, "objc", em)
}

// MineRNNativeEmitsSwift extracts React Native native event emissions from Swift source code.
func MineRNNativeEmitsSwift(src []byte, callerLookup func(line int) string, em *tsemitter.NodeEmitter) {
	mineRNNativeEmits(src, rnSwiftSendEventRe, callerLookup, "swift", em)
}

func mineRNNativeEmits(src []byte, re *regexp.Regexp, callerLookup func(line int) string, language string, em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil || callerLookup == nil {
		return
	}
	filePath := em.FilePath
	result := em.Result
	matches := re.FindAllSubmatchIndex(src, -1)
	if len(matches) == 0 {
		return
	}
	for _, m := range matches {
		name := string(src[m[2]:m[3]])
		if name == "" {
			continue
		}
		line := srcutils.LineAt(src, m[0])
		caller := callerLookup(line)
		if caller == "" {
			continue
		}
		eventNode := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: false,
			Kind: basetypes.KindEvent, Name: name, FilePath: filePath, Language: language,
			StartLine: line, EndLine: line, Meta: map[string]any{
				basetypes.MetaEventKind: basetypes.EventKindPubSub,
				basetypes.MetaTransport: RNNativeEventTransport,
				basetypes.MetaName:      name,
			},
		})
		// Deduplicate event node by ID
		var exists bool
		for _, n := range result.Nodes {
			if n.ID == eventNode.ID {
				exists = true
				break
			}
		}
		if !exists {
			result.AddNode(eventNode)
		}
		edge := em.Edge(tsemitter.EdgeSpec{
			From: caller, To: basetypes.ToNode{ID: eventNode.ID, IsResolved: true},
			Kind: basetypes.EdgeListensOn, SourceFile: filePath, Line: line,
			Origin: basetypes.OriginASTInferred, Meta: map[string]any{
				basetypes.MetaMethod:    "sendEventWithName",
				basetypes.MetaTransport: RNNativeEventTransport,
			},
		})
		result.AddEdge(edge)
	}
}
