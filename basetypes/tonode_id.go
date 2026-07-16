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
	SourceMark     = "Source"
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
// Key:value: 命名字段（仅非空输出）
func (t ToNode) encodeToNode() string {
	var b strings.Builder
	if t.IsResolved && t.isComplete() {
		b.WriteString(ResolvedNodePrefix)
	} else {
		b.WriteString(UnresolvedNodePrefix)
	}

	line := t.StartLine
	col := t.StartCol
	if !t.isComplete() {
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
	if t.Source != "" {
		fmt.Fprintf(&b, "::[%s:%s]", SourceMark, t.Source)
	}
	if t.Version != "" {
		fmt.Fprintf(&b, "::[%s:%s]", VersionMark, t.Version)
	}

	return b.String()
}

// isComplete 判断 ToNode 携带的信息是否足够唯一定位目标符号。
// 完整 = 能定位到源码中一个具体符号，不允许信息残缺。
// 各 NodeKind 的完整条件按其标识方式区分：
//   - 源码坐标型：需要 filePath + startLine + name
//   - 范围内部型：从不完整（param/local）
//   - 逻辑标识型：通过 importPath/语言+名称 等逻辑字段标识
func (t ToNode) isComplete() bool {
	// 内置符号判定（SourceStd + KindBuiltin），不依赖 PkgName。
	if t.NodeKind == KindBuiltin && t.Source == SourceStd {
		return t.Language != "" && t.Name != ""
	}

	// 已知导入路径的外部依赖判定（SourceImport）。
	// 仅知道 import 路径,不知道具体定义位置,需要 Resolver 查找。
	// 与 SourceExt 一致:需要源码坐标才视为完整。
	if t.Source == SourceImport {
		if t.FilePath != "" && t.StartLine > 0 {
			return t.Name != "" || t.Method != ""
		}
		return false
	}

	// 未知来源判定（SourceUnknown）— 本文件未找到定义，待 resolver 匹配。
	// 完整条件：有语言标识 + 有符号名称（Name 或 Method）。
	if t.Source == SourceUnknown {
		return t.Language != "" && (t.Name != "" || t.Method != "")
	}

	// 标准库来源判定（SourceStd + 非 Builtin）。
	// 需要 PkgName 定位包路径，仅 Builtin 在顶层分支已处理。
	if t.Source == SourceStd {
		baseOk := t.PkgName != "" && t.Language != ""
		if t.NodeKind == KindMethod {
			return baseOk && t.Method != ""
		}
		return baseOk && t.Name != ""
	}

	// 本地定义节点（无 Source 或 SourceLocal）— 需要源码坐标。
	if t.Source == "" || t.Source == SourceLocal {
		// fall through to switch below
	} else {
		// SourceRpc / SourceSys 等其他来源，保守处理
		return t.Language != "" && (t.Name != "" || t.Method != "")
	}

	switch t.NodeKind {
	// === 源码坐标型：文件路径 + 行号 + 名称 ===
	case KindFile:
		return t.FilePath != "" && t.Name != ""
	case KindFunction, KindType, KindInterface:
		return t.FilePath != "" && t.StartLine > 0 && t.Name != ""
	case KindVariable, KindConstant:
		return t.FilePath != "" && t.Name != ""
	case KindClosure:
		return t.FilePath != "" && t.StartLine > 0 && t.Name != ""
	case KindMethod:
		return t.FilePath != "" && t.StartLine > 0 && (t.Name != "" || t.Method != "")
	case KindField:
		return t.FilePath != "" && t.Name != ""
	case KindEnumMember:
		return t.FilePath != "" && t.Name != ""
	case KindGenericParam:
		return t.FilePath != "" && t.TypeName != "" && t.Name != ""
	case KindTodo:
		return t.FilePath != "" && t.StartLine > 0
	case KindMacro:
		return t.FilePath != "" && t.Name != ""
	case KindDoc:
		return t.FilePath != "" && t.Name != ""

	// === 范围内部型：从不完整 ===
	case KindParam, KindLocal:
		return false

	// === 逻辑标识型：通过逻辑字段标识 ===
	case KindImport:
		// 两种完成状态都接受：
		// 1. 有源码坐标（Node 自身视角，通过 ToNode{...}.ToNodeID() 生成）
		// 2. 有导入路径+类型（Edge 目标视角，通过 ToNode{KindImport, ...} 生成）
		return (t.FilePath != "" && t.Name != "") ||
			(t.PkgName != "" && t.ImportType != "")
	case KindModule:
		return t.Name != "" && t.Language != "" && t.PkgName != ""
	case KindGRPC:
		return t.Name != "" && t.Method != ""
	case KindTable, KindColumn, KindConfigKey, KindFlag, KindEvent,
		KindMigration, KindFixture, KindTeam, KindRelease, KindLicense,
		KindString, KindResource, KindKustomization, KindImage, KindArtifact,
		KindAgent, KindContractBridge, KindTopic, KindPackage:
		return t.Name != ""

	// === 未知类型：保守 ===
	default:
		return t.FilePath != "" && t.StartLine > 0
	}
}

// ifElse 返回非空字符串，否则返回默认值
func ifElse(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}
