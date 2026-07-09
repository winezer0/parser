package basetypes

// === 常量定义 ===

// EvidenceMaxLength 代码证据最大长度
const EvidenceMaxLength = 50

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
