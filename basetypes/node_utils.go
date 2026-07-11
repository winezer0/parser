package basetypes

import (
	"fmt"
	"strings"
)

const closurePrefix = "closure@"

func MakeClosureName(line int) string {
	return fmt.Sprintf("%s%d", closurePrefix, line)
}

// EnclosingFromID 利用统一格式节点ID提取所属上级对象的标识
// 入参 id 为统一格式（NODE::... 或 UNRS::...）节点标识，通过 ParseUnifiedNodeID 解析
// 入参 kind 为当前节点的类型标识
//
// 对各节点类型的提取策略：
//   - Method / Field / EnumMember：取 ToNode.TypeName 作为所属类型名
//   - Closure：取 ToNode.TypeName 作为外层函数/类型名
//   - 其余类型：不适用，两返回值均为空
//
// 返回 ownerID 为属主对象的统一格式标识（因无属主行/列信息，标记为 UNRS::...）
// 返回 ownerName 为属主对象的展示用简称（点号分隔路径的最后一段名称）
func EnclosingFromID(id string, kind NodeKind) (ownerID, ownerName string) {
	tn := ParseUnifiedNodeID(id)

	// 仅 Method / Field / EnumMember / Closure 具备所属对象
	switch kind {
	case KindMethod, KindField, KindEnumMember, KindClosure:
	default:
		return "", ""
	}

	if tn.TypeName == "" {
		return "", ""
	}

	// 提取展示用简称（取点号分隔最后一段）
	ownerName = lastIDSegment(tn.TypeName)

	// 构造属主节点的统一格式标识
	// 因不掌握属主的行/列位置，标记为 unresolved
	ownerTn := ToNode{
		NodeKind: ownerKindFor(kind),
		Name:     tn.TypeName,
		FilePath: tn.FilePath,
	}
	ownerID = ownerTn.EncodeToNode()
	return
}

// ownerKindFor 根据子节点类型推断属主节点的 NodeKind
func ownerKindFor(kind NodeKind) NodeKind {
	if kind == KindClosure {
		return KindFunction
	}
	return KindType
}

// EnclosingShortName 提取节点ID的展示用简称
// 通过 ParseUnifiedNodeID 解析统一格式，返回 Name 字段末尾点号后的最后一段
func EnclosingShortName(id string) string {
	tn := ParseUnifiedNodeID(id)
	if tn.Name != "" {
		return lastIDSegment(tn.Name)
	}
	return ""
}

// lastIDSegment 获取标识符中最后一个以点号分隔的片段，即对外展示的简称
func lastIDSegment(s string) string {
	if i := strings.LastIndexByte(s, '.'); i >= 0 {
		return s[i+1:]
	}
	return s
}
