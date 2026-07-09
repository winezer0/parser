package basetypes

import (
	"strings"
)

// EnclosingFromID TODO 需要分析功能原理并进行优化
// EnclosingFromID 仅通过节点 ID 和类型解析出其所属上级对象，无需访问图谱数据。
// 该方法适用于 ID 规则中已内嵌所属对象信息的节点类型，对应规则如下：
//
//   - 方法：<文件>::<所属类型>.<方法名> → 上级对象为 <文件>::<所属类型>
//   - 字段：<文件>::<所属对象>.<字段名> → 上级对象为 <文件>::<所属对象>
//   - 枚举成员：<文件>::<枚举类型>.<成员名> → 上级对象为 <枚举类型>
//   - 闭包：<文件>::<上级对象>#closure@N → 上级对象为 <文件>::<上级对象>
//
// 其余节点类型，或是方法、字段、闭包的 ID 中未包含上级对象片段时，两个返回值均为空。
// 方法返回的名称为上级对象的简称（路径最后一段名称）。
//
// 该接口为独立解析逻辑，供 Node.Brief 方法调用。
// 若调用方具备图谱查询能力，建议优先使用信息更完整的 EdgeMemberOf 关联边查询，
// 它可解析出 ID 中未记录的上级对象。
func EnclosingFromID(id string, kind NodeKind) (ownerID, ownerName string) {
	s := id
	sep := strings.Index(s, "::")
	if sep < 0 {
		return "", ""
	}
	file, symbol := s[:sep], s[sep+2:]
	switch kind {
	case KindClosure:
		// "<enclosing>#closure@<line>" -- the owner is the segment
		// before the first '#'.
		if h := strings.IndexByte(symbol, '#'); h > 0 {
			owner := symbol[:h]
			return file + "::" + owner, lastIDSegment(owner)
		}
		return "", ""
	case KindMethod, KindField, KindEnumMember:
		// "<Owner>.<member>" -- the owner is everything before the
		// last '.'.
		if dot := strings.LastIndexByte(symbol, '.'); dot > 0 {
			owner := symbol[:dot]
			return file + "::" + owner, lastIDSegment(owner)
		}
		return "", ""
	default:
		return "", ""
	}
}

// lastIDSegment 获取标识符中最后一个以点号分隔的片段，也就是对外展示的简称
func lastIDSegment(s string) string {
	if i := strings.LastIndexByte(s, '.'); i >= 0 {
		return s[i+1:]
	}
	return s
}

// EnclosingShortName 用于获取所属对象标识或节点ID的展示用简称，
// 截取内容为以双冒号 `::` 或点号 `.` 分隔的最后一段字符。
// 适用于仅持有对象ID、未解析出完整节点的场景。
func EnclosingShortName(s string) string {
	if i := strings.LastIndex(s, "::"); i >= 0 {
		s = s[i+2:]
	}
	return lastIDSegment(s)
}
