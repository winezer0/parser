package basetypes

import (
	"fmt"
	"strings"
)

// isComplete 判断 ToNode 携带的信息是否足够唯一定位目标符号。
// 完整 = 能定位到源码中一个具体符号，不允许信息残缺。
// 各 NodeKind 的完整条件按其标识方式区分：
//   - 源码坐标型：需要 filePath + startLine + name
//   - 范围内部型：从不完整（param/local，依赖 OwnerID 定位）
//   - 逻辑标识型：通过 importPath/语言+名称 等逻辑字段标识
func (t ToNode) isComplete() bool {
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
		// 1. 有源码坐标（Node 自身视角，通过 BuildNodeID 生成）
		// 2. 有导入路径+类型（Edge 目标视角，通过 MakeToNodeIMPORT 生成）
		return (t.FilePath != "" && t.Name != "") ||
			(t.Package != "" && t.ImportType != "")
	case KindBuiltin:
		return t.Language != "" && t.Name != "" && t.Origin == OriginStd
	case KindModule:
		return t.Name != "" && t.Language != "" && t.Package != ""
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

// ToString 使用统一格式输出
// 已解析节点优先返回 t.ID（保持已有节点标识不变）
func (t ToNode) ToString() string {
	if t.IsResolved && t.ID != "" {
		return t.ID
	}
	return t.EncodeToNode()
}

// ToNodeID 生成节点标识字符串（统一格式）
func (t ToNode) ToNodeID() string {
	return t.EncodeToNode()
}

// ToNodeParamID 生成参数节点标识（统一格式，Method/PosIndex 由 EncodeToNode 编码）
func (t *ToNode) ToNodeParamID(methodName string, pos int) string {
	t.Method = methodName
	t.PosIndex = pos
	return t.EncodeToNode()
}

// EncodeToNode 将 ToNode 编码为统一格式
// 格式：PREFIX::[K]::[N]::[F]::[L]::[C]  ( [Key:value] )*
// PREFIX: NODE（已解析）或 UNRS（未解析）
// K: 节点类型（function/type/method...）
// N: 符号名
// F: 文件路径
// L: 起始行号
// C: 起始列号
// Key:value: 命名字段（仅非空输出）
func (t ToNode) EncodeToNode() string {
	if t.IsResolved && t.ID != "" {
		return t.ID
	}

	var b strings.Builder
	if t.IsResolved && t.isComplete() {
		b.WriteString("NODE")
	} else {
		b.WriteString("UNRS")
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
	fmt.Fprintf(&b, "::[%s]::[%s]::[%s]::[%d]::[%d]",
		string(t.NodeKind), t.Name,
		ifElse(t.FilePath, ""), line, col)

	if t.QualName != "" {
		fmt.Fprintf(&b, "::[QualName:%s]", t.QualName)
	}
	if t.Package != "" {
		fmt.Fprintf(&b, "::[Package:%s]", t.Package)
	}
	if t.TypeName != "" {
		fmt.Fprintf(&b, "::[TypeName:%s]", t.TypeName)
	}
	if t.Method != "" {
		fmt.Fprintf(&b, "::[Method:%s]", t.Method)
	}
	if t.OwnerID != "" {
		fmt.Fprintf(&b, "::[OwnerID:%s]", t.OwnerID)
	}
	if t.ImportType != "" {
		fmt.Fprintf(&b, "::[ImportType:%s]", t.ImportType)
	}
	if t.Language != "" {
		fmt.Fprintf(&b, "::[Language:%s]", t.Language)
	}
	if t.RepoPrefix != "" {
		fmt.Fprintf(&b, "::[RepoPrefix:%s]", t.RepoPrefix)
	}
	if t.PosIndex > 0 {
		fmt.Fprintf(&b, "::[PosIndex:%d]", t.PosIndex)
	}
	if t.ScopeStart > 0 {
		fmt.Fprintf(&b, "::[ScopeStart:%d]", t.ScopeStart)
	}
	if t.ArgCount != nil {
		fmt.Fprintf(&b, "::[ArgCount:%d]", *t.ArgCount)
	}
	if t.Alias != "" {
		fmt.Fprintf(&b, "::[Alias:%s]", t.Alias)
	}
	if t.Origin != "" {
		fmt.Fprintf(&b, "::[Origin:%s]", t.Origin)
	}
	if t.Version != "" {
		fmt.Fprintf(&b, "::[Version:%s]", t.Version)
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
