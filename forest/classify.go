package forest

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

func classifyKind(language, t string) basetypes.NodeKind {
	if t == "" {
		return ""
	}
	if perLang, ok := languageKindMap[language]; ok {
		if k, ok := perLang[t]; ok {
			return k
		}
	}

	// 优先匹配方法相关规则
	// 原因：method_*（方法）属于更具体的规则，优先级高于 function_*（普通函数）
	// 避免方法声明被误判为普通函数
	switch {
	case hasAnySuffix(t, "method_definition", "method_declaration", "method_signature", "method_spec"):
		return basetypes.KindMethod
	case hasAnySuffix(t, "function_definition", "function_declaration", "function_signature", "function_spec", "function_item"):
		return basetypes.KindFunction
	case hasAnySuffix(t, "class_definition", "class_declaration", "class_specifier"):
		return basetypes.KindType
	case hasAnySuffix(t, "interface_definition", "interface_declaration"):
		return basetypes.KindInterface
	case hasAnySuffix(t, "trait_definition", "trait_declaration"):
		return basetypes.KindInterface
	case hasAnySuffix(t, "struct_definition", "struct_declaration", "struct_specifier", "struct_item"):
		return basetypes.KindType
	case hasAnySuffix(t, "enum_definition", "enum_declaration", "enum_specifier", "enum_item"):
		return basetypes.KindType
	case hasAnySuffix(t, "union_definition", "union_declaration", "union_specifier"):
		return basetypes.KindType
	case hasAnySuffix(t, "type_definition", "type_declaration", "type_alias_declaration", "type_alias", "type_item"):
		return basetypes.KindType
	case hasAnySuffix(t, "module_definition", "module_declaration", "namespace_definition", "namespace_declaration"):
		return basetypes.KindPackage
	case hasAnySuffix(t, "constant_declaration", "const_declaration", "const_item"):
		return basetypes.KindConstant
	case hasAnySuffix(t, "variable_declaration", "var_declaration"):
		return basetypes.KindVariable
	case hasAnySuffix(t, "field_declaration", "field_definition"):
		return basetypes.KindField
	case hasAnySuffix(t, "macro_definition", "macro_declaration"):
		return basetypes.KindFunction
	}

	// 第三层：通配关键词匹配（兜底方案）
	// 覆盖 tree-sitter 生态中非标准命名的节点类型
	// 例如 fn_item（Rust 旧语法）、defn（Clojure）、trait_definition（单独匹配）
	lower := strings.ToLower(t)
	switch {
	case containsAnyWord(lower, "function", "fn_", "def", "sub"):
		return basetypes.KindFunction
	case containsAnyWord(lower, "class", "struct", "record", "type_", "contract"):
		return basetypes.KindType
	case containsAnyWord(lower, "interface", "trait"):
		return basetypes.KindInterface
	case containsAnyWord(lower, "method", "procedure"):
		return basetypes.KindMethod
	case containsAnyWord(lower, "import", "include", "use_"):
		return basetypes.KindImport
	case containsAnyWord(lower, "module", "namespace"):
		return basetypes.KindPackage
	case containsAnyWord(lower, "const", "constant"):
		return basetypes.KindConstant
	case containsAnyWord(lower, "var_", "variable"):
		return basetypes.KindVariable
	case containsAnyWord(lower, "field", "member"):
		return basetypes.KindField
	}
	return ""
}

// containsAnyWord 检查字符串中是否包含任意一个关键词（大小写不敏感，已由调用方统一小写）
func containsAnyWord(lower string, keywords ...string) bool {
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// languageKindMap 语言专属节点类型映射表
// 用于存放各语言 Tree-sitter 原生节点类型与项目标准图节点类型的自定义映射规则
// 使用场景：当某门语言的语法节点命名不遵循 *_definition、*_declaration 通用后缀规范，
// 导致通用遍历解析无法识别出任何代码定义时，就需要在此补充对应语言的映射配置
// 配置获取方式：运行配套工具 dump_kinds_test，扫描该语言语法库，提取真实节点名称来完善映射关系
var languageKindMap = map[string]map[string]basetypes.NodeKind{
	"erlang": {
		"fun_decl": basetypes.KindFunction,
		// 以 `-module(名称)` 这类语法为例：对应原生节点类型为 module_attribute
		// 其名称文本存放在子节点 atom 内部，通用名称提取工具 nodeName 无法识别提取
		// 因此该场景不做处理，交由 erlang.go 内部的正则降级规则单独解析
	},
	"haskell": {
		"function": basetypes.KindFunction,
		// signature 已移除：类型签名与函数定义在 Haskell AST 中各为独立节点，
		// 映射为 KindFunction 会导致重复节点（签名行+定义行各一）并将类型名 Int 误作函数名。
		// 函数定义行由 function 节点类型正常产出。
		"data_type":    basetypes.KindType,
		"newtype":      basetypes.KindType,
		"type_synonym": basetypes.KindType,
		// 上游 tree-sitter-haskell 语法库中，该规则节点名拼写为 type_synomym（本身存在拼写错误）
		// 代码里同时兼容两种写法，不依赖语法库修复该拼写问题
		"type_synomym": basetypes.KindType,
		"class":        basetypes.KindInterface,
		"instance":     basetypes.KindType,
	},
	"crystal": {
		"class_def":  basetypes.KindType,
		"module_def": basetypes.KindType,
		"struct_def": basetypes.KindType,
		"method_def": basetypes.KindMethod,
		"property":   basetypes.KindField,
		// type_declaration 在 Crystal 语法中表示带类型注解的变量/字段声明
		// （如 `property name : String` 中的 `name : String`），而非真正的类型定义。
		// 若不禁用，通用后缀匹配 `*_declaration` 会将其误判为 KindType，
		// 导致字段标识符 `name` 被错误归类为 type 节点。
		// 映射为空字符串使 classifyKind 返回 "" → walker 跳过该节点。
		"type_declaration": "",
	},
	"nim": {
		"proc_declaration": basetypes.KindFunction,
		"func_declaration": basetypes.KindFunction,
		"type_declaration": basetypes.KindType,
		// object_declaration、enum_declaration 这类节点会嵌套在 type_declaration（类型声明）节点内部
		// 仅对外层包裹节点生成解析节点，以此避免重复创建冗余节点
	},
	"ada": {
		"function_specification":  basetypes.KindFunction,
		"procedure_specification": basetypes.KindFunction,
	},
	"fortran": {
		"function":           basetypes.KindFunction,
		"function_statement": basetypes.KindFunction,
		"module":             basetypes.KindPackage,
		"module_statement":   basetypes.KindPackage,
	},
	"perl": {
		"function":                         basetypes.KindFunction,
		"subroutine_declaration_statement": basetypes.KindFunction,
	},
	"powershell": {
		"function_statement": basetypes.KindFunction,
		"class_statement":    basetypes.KindType,
	},
	"odin": {
		"procedure_declaration": basetypes.KindFunction,
		"struct_declaration":    basetypes.KindType,
		"package_declaration":   basetypes.KindPackage,
	},
	"cmake": {
		"function_def": basetypes.KindFunction,
		"macro_def":    basetypes.KindFunction,
	},
	"apex": {
		"class_declaration":   basetypes.KindType,
		"method_declaration":  basetypes.KindMethod,
		"trigger_declaration": basetypes.KindFunction,
	},
	"solidity": {
		"contract_declaration":  basetypes.KindType,
		"interface_declaration": basetypes.KindInterface,
		"modifier_definition":   basetypes.KindFunction,
		"event_definition":      basetypes.KindFunction,
		"enum_declaration":      basetypes.KindType,
		"struct_declaration":    basetypes.KindType,
		"import_directive":      basetypes.KindImport,
		// function_definition 映射为 KindMethod（而非默认 KindFunction）：
		// Solidity 中函数定义均在合约或接口内部，语义上属于方法。
		// 映射为 KindMethod 后 isMemberKindWalker 可正确生成 EdgeMemberOf 归属边。
		"function_definition": basetypes.KindMethod,
	},
	"tact": {
		"trait":            basetypes.KindInterface,
		"contract":         basetypes.KindType,
		"init_function":    basetypes.KindFunction,
		"receive_function": basetypes.KindFunction,
		"storage_function": basetypes.KindFunction,
	},
	"fsharp": {
		"function_or_value_defn": basetypes.KindFunction,
		"named_module":           basetypes.KindPackage,
		"record_type_defn":       basetypes.KindType,
		// type_definition 节点由通用后缀规则统一处理
	},
	"gdscript": {
		"class_name_statement": basetypes.KindType,
	},
	"jinja": {
		"macro_statement": basetypes.KindFunction,
	},
	"twig": {
		"macro_statement": basetypes.KindFunction,
	},
	"rescript": {
		"let_declaration":    basetypes.KindFunction,
		"module_declaration": basetypes.KindPackage,
		"type_declaration":   basetypes.KindType,
	},
	"objc": {
		"class_interface":           basetypes.KindType,
		"class_implementation":      basetypes.KindType,
		"method_declaration":        basetypes.KindMethod,
		"method_definition":         basetypes.KindMethod,
		"implementation_definition": basetypes.KindFunction,
	},
	"al": {
		"codeunit_declaration": basetypes.KindType,
		"table_declaration":    basetypes.KindType,
		"page_declaration":     basetypes.KindType,
		"procedure":            basetypes.KindMethod,
		// AL 语言的 procedure（过程/流程）节点，名称存放在其子节点 identifier 中
		// 同时测试用例里还出现了 attributed_procedure 包裹节点；
		// 以上两种结构最终都指向同一个标识符名称，统一做兼容处理
	},
}

// 检查字符串是否完全等于指定后缀，或以指定后缀结尾
// 遍历传入的多个后缀规则，只要命中任意一个就返回 true，全部不匹配则返回 false
func hasAnySuffix(s string, suffixes ...string) bool {
	for _, suf := range suffixes {
		if s == suf || strings.HasSuffix(s, suf) {
			return true
		}
	}
	return false
}

// nodeName 提取语法节点对应的标识符名称
// 优先读取标准 name 字段；读取失败则在**最多3层子节点**范围内查找类标识符节点
// 无有效名称时返回空字符串（对应匿名函数、无名结构体等场景）
//
// 仅递归向下查找3层节点，用于适配主流嵌套命名结构：
// 例1：Erlang fun_decl → function_clause → atom
// 例2：Nim proc_declaration → symbol_declaration → exported_symbol → identifier
// 限制递归深度可避免极端场景误取函数参数名，保证解析准确性
//
// 类标识符节点范围：包含通用标准节点，以及各语言专属名称节点
// 例如：constant（Ruby/Crystal 类名）、atom（Erlang）、variable（Haskell 绑定名）
// lower_case_identifier / upper_case_identifier（Elm 大小写标识符）等
// trimNodeName 清理名称中的引号等干扰字符
func trimNodeName(s string) string {
	return strings.Trim(strings.TrimSpace(s), "\"'`")
}

func nodeName(n *sitter.Node, src []byte) string {
	if name := n.ChildByFieldName("name"); name != nil {
		return trimNodeName(name.Content(src))
	}
	return findFirstNameIn(n, src, 3)
}

// findFirstNameIn 在指定最大递归深度内，查找第一个合法标识符节点并返回其文本内容
// 深度逐层递减，深度耗尽或节点为空则终止查找并返回空字符串
func findFirstNameIn(n *sitter.Node, src []byte, depth int) string {
	if n == nil || depth < 0 {
		return ""
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		c := n.NamedChild(i)
		if c == nil {
			continue
		}
		if isIdentifierKind(c.Type()) {
			return trimNodeName(c.Content(src))
		}
		if name := findFirstNameIn(c, src, depth-1); name != "" {
			return name
		}
	}
	return ""
}

// isIdentifierKind 判断当前节点类型是否属于合法标识符/名称节点
// 匹配通用标识符、专用名称节点以及多门语言特有的名称类型
func isIdentifierKind(t string) bool {
	return strings.Contains(t, "identifier") ||
		t == "name" ||
		t == "type_identifier" ||
		t == "constant" ||
		t == "variable" ||
		t == "atom"
}
