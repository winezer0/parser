package basetypes

import (
	"fmt"
	"strings"
)

const (
	QualNameMark   = "QualName"
	PkgNameMark    = "PkgName"
	RepoPrefixMark = "RepoPrefix"
	TypeNameMark   = "TypeName"
	MethodMark     = "Method"
	ImportTypeMark = "ImportType"
	LanguageMark   = "Language"
	EcosysMark     = "Ecosys"
	PosIndexMark   = "PosIndex"
	ArgCountMark   = "ArgCount"
	AliasMark      = "Alias"
	VersionMark    = "Version"
)

// ToNodeID 将 ToNode 编码为统一格式
func (t ToNode) ToNodeID() string {
	if t.IsResolved && t.ID != "" {
		return t.ID
	}
	return t.InitID()
}

// InitID 将 ToNode 初始化为统一格式
func (t ToNode) InitID() string {
	t.ID = t.encodeToNode()
	return t.ID
}

// encodeToNode 将 ToNode 编码为统一格式
// 格式：PREFIX::[K]::[N]::[F]::[L]::[C]  ( [Key:value] )*
// PREFIX: NODE（已解析）或 UNRS（未解析）
// K: 节点类型（function/type/method...）
// N: 符号名
// F: 文件路径
// L: 起始行号
// C: 起始列号
// Key:value: 命名字段（仅空输出）
// 注意：前缀仅由 IsResolved 决定，不再使用 isComplete() 判断。
// 每个 ToNode 创建点应自行判断 IsResolved 是否有完整信息。
func (t ToNode) encodeToNode() string {
	var b strings.Builder
	if t.IsResolved {
		b.WriteString(ResolvedNodePrefix)
	} else {
		b.WriteString(UnresolvedNodePrefix)
	}

	line := t.StartLine
	col := t.StartCol
	if !t.IsResolved {
		if line == 0 {
			line = -1
		}
		if col == 0 {
			col = -1
		}
	}
	filepath := ifElse(t.FilePath, "")
	fmt.Fprintf(&b, "[%v]::[%s]::[%s]::[%d]::[%d]", t.NodeKind, t.Name, filepath, line, col)

	if t.QualName != "" {
		fmt.Fprintf(&b, "::[%s:%s]", QualNameMark, t.QualName)
	}
	if t.PkgName != "" {
		fmt.Fprintf(&b, "::[%s:%s]", PkgNameMark, t.PkgName)
	}
	if t.RepoPrefix != "" {
		fmt.Fprintf(&b, "::[%s:%s]", RepoPrefixMark, t.RepoPrefix)
	}
	if t.TypeName != "" {
		fmt.Fprintf(&b, "::[%s:%s]", TypeNameMark, t.TypeName)
	}
	if t.Method != "" {
		fmt.Fprintf(&b, "::[%s:%s]", MethodMark, t.Method)
	}
	if t.ImportType != "" {
		fmt.Fprintf(&b, "::[%s:%s]", ImportTypeMark, t.ImportType)
	}
	if t.Language != "" {
		fmt.Fprintf(&b, "::[%s:%s]", LanguageMark, t.Language)
	}
	if t.Ecosys != "" {
		fmt.Fprintf(&b, "::[%s:%s]", EcosysMark, t.Ecosys)
	}
	if t.PosIndex > 0 {
		fmt.Fprintf(&b, "::[%s:%d]", PosIndexMark, t.PosIndex)
	}
	if t.ArgCount != nil {
		fmt.Fprintf(&b, "::[%s:%d]", ArgCountMark, *t.ArgCount)
	}
	if t.Alias != "" {
		fmt.Fprintf(&b, "::[%s:%s]", AliasMark, t.Alias)
	}
	if t.Version != "" {
		fmt.Fprintf(&b, "::[%s:%s]", VersionMark, t.Version)
	}

	return b.String()
}

// ifElse 返回非空字符串，否则返回默认值
func ifElse(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}
