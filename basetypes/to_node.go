package basetypes

import (
	"fmt"
	"strings"
)

// === 常量定义 ===

// PrefixType 前缀类型常量，标识节点来源
// 同一目标节点，不同调用链路可拥有不同PrefixType，归属Edge而非Node/ToNode
// 示例：本地代码调用标准库fmt → PrefixTypeStd；本地代码调用内部私有仓库包 → PrefixTypeExt
const (
	PrefixTypeLocal = "local" // 当前工作空间/仓库内本地定义节点，示例：本仓库内部函数调用
	PrefixTypeExt   = "ext"   // 内部私有依赖包节点，示例：公司内部私有模块、私有Git仓库依赖
	PrefixTypeStd   = "std"   // 语言标准库内置节点，示例：go fmt、java.lang、python builtins
	PrefixTypeSys   = "sys"   // 系统底层调用节点，示例：操作系统API、socket、文件系统底层调用
	PrefixTypeDep   = "dep"   // 第三方开源依赖包节点，示例：github.com/gin-gonic/gin、npm lodash
)

// ImportType 导入关系细分类型常量，区分不同导入对象
const (
	ImportTypePackage  = "package"  // 完整包导入，示例：import "fmt"
	ImportTypeFile     = "file"     // 单文件导入，示例：ts import "./utils.ts"
	ImportTypeClass    = "class"    // 类导入(Java/TS等)，示例：import java.util.List
	ImportTypeModule   = "module"   // 模块导入，示例：python import numpy
	ImportTypeFunction = "function" // 函数单独导入，示例：from math import sin
	ImportTypeConstant = "constant" // 常量导入，示例：from config import MAX_TIMEOUT
	ImportTypeVariable = "variable" // 变量导入，示例：import { userName } from "./user"
)

// Language 跨语言图谱统一语言标识常量
const (
	LanguageGo         = "go"
	LanguagePython     = "python"
	LanguageJava       = "java"
	LanguageTypeScript = "typescript"
	LanguageJavaScript = "javascript"
	LanguageRust       = "rust"
	LanguageCpp        = "cpp"
	LanguageC          = "c"
	LanguageCSharp     = "csharp"
	LanguagePHP        = "php"
	LanguageKotlin     = "kotlin"
	LanguageRuby       = "ruby"
	LanguageSwift      = "swift"
)

// EvidenceMaxLength 代码证据最大长度
const EvidenceMaxLength = 50

// ToNode 边的目标节点描述（统一 resolved 和 unresolved）
// 用于记录边的目标节点完整信息，支持已解析和未解析两种状态
type ToNode struct {
	// === 核心标识字段 ===
	ID         NodeString `json:"id"`          // 节点ID（resolved 时为真实节点ID，unresolved 时为虚拟ID）
	IsResolved bool       `json:"is_resolved"` // 是否已解析

	// === 基础名称字段 ===
	Name     string `json:"name,omitempty"`      // 符号名称
	QualName string `json:"qual_name,omitempty"` // 限定名（pkg.Type.Method）

	// === 文件路径与源码位置 ===
	FilePath  string `json:"file_path,omitempty"`  // 节点定义文件路径。对应 Node.FilePath
	StartLine int    `json:"start_line,omitempty"` // 起始行号。对应 Node.StartLine
	StartCol  int    `json:"start_col,omitempty"`  // 起始列号。对应 Node.StartCol

	// === 参数数量 ===
	ArgCount *int `json:"arg_count,omitempty"` // 调用实参数量或声明形参数量

	// === 包/模块字段 ===
	Package    string `json:"package,omitempty"`     // 包名/导入路径
	Module     string `json:"module,omitempty"`      // 模块路径（跨仓库）
	// RepoPrefix 目标节点所属的依赖包全路径标识。
	// 对应 Go module path、npm package name、Cargo crate 等包管理器的规范路径。
	// 使用场景与 Node.RepoPrefix 相同，
	// 在 unresolved 节点中用于构造虚拟 ID 和后续按仓库前缀做去重/匹配。
	RepoPrefix string `json:"repo_prefix,omitempty"`

	// === 所有者 ===
	OwnerID string `json:"owner_id,omitempty"` // 所有者符号 ID（local/param 的作用域函数）

	// === 位置下标（参数等用）===
	PosIndex int `json:"pos_index,omitempty"` // 位置下标（param 节点参数位置）

	// === 作用域起始行（local 节点用）===
	ScopeStart int `json:"scope_start,omitempty"` // 作用域起始行（local 节点的 ownerStartLine）

	// === 节点实体分类（与 Node.Kind 同类型）===
	NodeKind NodeKind `json:"node_kind,omitempty"` // 目标符号类型

	// === 类型细分字段（方法/GRPC专用）===
	TypeName string `json:"type_name,omitempty"` // 所属类型名（方法/字段）

	// === 导入关系专属字段 ===
	ImportType string `json:"import_type,omitempty"` // 导入类型：package/file/class/module/function/constant/variable
	ImportPath string `json:"import_path,omitempty"` // 导入路径（文件路径或命名空间路径）
	Alias      string `json:"alias,omitempty"`       // 绑定级别的本地别名；仅作补充展示，不参与编码与去重
	IsWildcard bool   `json:"is_wildcard,omitempty"` // 是否通配符接收器

	// === GRPC场景专属字段 ===
	Service string `json:"service,omitempty"` // GRPC服务名
	Method  string `json:"method,omitempty"`  // GRPC方法名 / 普通方法名

	// === 语言标识字段（跨语言调用）===
	Language string `json:"language,omitempty"`  // 目标语言（如 go, python, java）

	// === 节点前缀类型（标识节点来源）===
	PrefixType string `json:"prefix_type,omitempty"` // 节点前缀类型：ext/std/sys/dep/local

	// === 扩展元数据 ===
	Meta map[string]any `json:"meta,omitempty"`
}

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
			(t.ImportPath != "" && t.ImportType != "")
	case KindBuiltin:
		return t.Language != "" && t.Name != "" && t.PrefixType == PrefixTypeStd
	case KindModule:
		return t.Name != ""
	case KindGRPC:
		return t.Service != "" && t.Method != ""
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
		return string(t.ID)
	}
	return string(t.EncodeToNode())
}

// ToNodeID 生成节点标识字符串（统一格式）
func (t ToNode) ToNodeID() NodeString {
	return t.EncodeToNode()
}

// ToNodeParamID 生成参数节点标识（统一格式，Method/PosIndex 由 EncodeToNode 编码）
func (t ToNode) ToNodeParamID(methodName string, pos int) NodeString {
	t.Method = methodName
	t.PosIndex = pos
	return t.EncodeToNode()
}

// ParseToNode 从字符串解析 ToNode（统一格式）
// 解析规则：
//   - 空字符串 → 空 ToNode
//   - NODE:: / UNRS:: 开头 → 统一格式解析
//   - 其余 → 空 ToNode（非统一格式，已不再产生）
func ParseToNode(to NodeString) ToNode {
	s := string(to)
	if s == "" {
		return ToNode{}
	}

	if strings.HasPrefix(s, "NODE::") || strings.HasPrefix(s, UnifiedUnresolvedMarker) {
		tn := ParseUnifiedNodeID(to)
		if tn.Name != "" || tn.NodeKind != "" || tn.FilePath != "" {
			return tn
		}
	}
	return ToNode{}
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
func (t ToNode) EncodeToNode() NodeString {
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
	if t.Service != "" {
		fmt.Fprintf(&b, "::[Service:%s]", t.Service)
	}
	if t.ImportType != "" {
		fmt.Fprintf(&b, "::[ImportType:%s]", t.ImportType)
	}
	if t.ImportPath != "" {
		fmt.Fprintf(&b, "::[ImportPath:%s]", t.ImportPath)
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

	return NodeString(b.String())
}

// ParseUnifiedNodeID 从统一格式解析 ToNode
// 先尝试解析为统一格式，失败返回空 ToNode（调用方可回退到旧格式解析）
func ParseUnifiedNodeID(id NodeString) ToNode {
	s := string(id)

	isResolved := strings.HasPrefix(s, "NODE::")
	if !isResolved && !strings.HasPrefix(s, "UNRS::") {
		return ToNode{}
	}

	body := s[strings.Index(s, "::")+2:]
	parts := splitBracketAware(body, 0)
	if len(parts) < 5 {
		return ToNode{}
	}

	tn := ToNode{ID: id, IsResolved: isResolved}

	tn.NodeKind = NodeKind(extractBracketContent(parts[0]))
	tn.Name = extractBracketContent(parts[1])
	tn.FilePath = extractBracketContent(parts[2])
	tn.StartLine = intValOrZero(extractBracketContent(parts[3]))
	tn.StartCol = intValOrZero(extractBracketContent(parts[4]))

	for i := 5; i < len(parts); i++ {
		content := extractBracketContent(parts[i])
		if content == "" {
			continue
		}
		idx := strings.IndexByte(content, ':')
		if idx < 0 {
			continue
		}
		key := content[:idx]
		valStr := content[idx+1:]

		switch key {
		case "QualName":
			tn.QualName = valStr
		case "Package":
			tn.Package = valStr
		case "TypeName":
			tn.TypeName = valStr
		case "Method":
			tn.Method = valStr
		case "OwnerID":
			tn.OwnerID = valStr
		case "Service":
			tn.Service = valStr
		case "ImportType":
			tn.ImportType = valStr
		case "ImportPath":
			tn.ImportPath = valStr
		case "Language":
			tn.Language = valStr
		case "RepoPrefix":
			tn.RepoPrefix = valStr
		case "PosIndex":
			tn.PosIndex = intValOrZero(valStr)
		case "ScopeStart":
			tn.ScopeStart = intValOrZero(valStr)
		case "ArgCount":
			if n := intValOrZero(valStr); valStr != "" {
				tn.ArgCount = &n
			}
		case "Alias":
			tn.Alias = valStr
		}
	}

	return tn
}

// ifElse 返回非空字符串，否则返回默认值
func ifElse(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}

// extractBracketContent 提取 [] 包裹的内容
// 例如："[function]" -> "function", "[dep::std::hash::pedersen]" -> "dep::std::hash::pedersen"
func extractBracketContent(part string) string {
	if strings.HasPrefix(part, "[") && strings.HasSuffix(part, "]") {
		return part[1 : len(part)-1]
	}
	return part
}
