package langutils

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
)

// RNNativeEventTransport 标识 React Native 原生事件传输类型。
const RNNativeEventTransport = "rn_native_event"

var (
	rnObjCSendEventRe  = regexp.MustCompile(`sendEventWithName:\s*@"([^"]+)"`)
	rnSwiftSendEventRe = regexp.MustCompile(`sendEvent\s*\(\s*withName:\s*"([^"]+)"`)
)

// RNNativeEvent 描述 React Native 原生事件。
type RNNativeEvent struct {
	Name     string
	Line     int
	Language string
}

// MineRNNativeEmitsObjC 从 Objective-C 源码中提取 React Native 原生事件发射。
func MineRNNativeEmitsObjC(src []byte, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	mineRNNativeEmits(src, rnObjCSendEventRe, callerLookup, "objc", em)
}

// MineRNNativeEmitsSwift 从 Swift 源码中提取 React Native 原生事件发射。
func MineRNNativeEmitsSwift(src []byte, callerLookup func(line int) string, em *basetypes.NodeEmitter) {
	mineRNNativeEmits(src, rnSwiftSendEventRe, callerLookup, "swift", em)
}

func mineRNNativeEmits(src []byte, re *regexp.Regexp, callerLookup func(line int) string, language string, em *basetypes.NodeEmitter) {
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
		line := LineAt(src, m[0])
		caller := callerLookup(line)
		if caller == "" {
			continue
		}
		eventNode := &basetypes.Node{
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
		eventNode = em.PrepareNode(eventNode)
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
		edge := &basetypes.Edge{
			From:       caller,
			To:         eventNode.ID,
			Kind:       basetypes.EdgeListensOn,
			SourceFile: filePath,
			Line:       line,
			Origin:     basetypes.OriginASTInferred,
			Meta: map[string]any{
				basetypes.MetaMethod:    "sendEventWithName",
				basetypes.MetaTransport: RNNativeEventTransport,
			},
		}
		result.AddEdge(em.PrepareEdge(edge))
	}
}
