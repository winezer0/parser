// Package forest 长尾编程语言通用解析适配器
// 基于 go-sitter-forest 生态（支持510+种语言）封装成 Gortex 标准解析器
// 解析粒度：仅提取代码签名（函数/方法/类型/接口/变量/常量），生成文件到符号的定义关联边
// 若语法库自带 tags.scm 规则，会额外尽力解析函数调用、导入引用关系
//
// 主流语言（Go、TS、Python、Rust 等）使用专属定制解析器，可生成数据流、ORM、契约等深度关联；
// 本包专门处理其余所有小众、长尾编程语言。
package forest

import (
	"sync"
	"unsafe"

	"github.com/winezer0/parser/basetypes"
	prequery2 "github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// GetLanguageFn 获取原生 C 语言 TSLanguage 指针的函数类型
// 所有基于 forest 的语言模块，都会向外暴露同名方法：forestpkg.GetLanguage
type GetLanguageFn func() unsafe.Pointer

// GetQueryFn 读取语法库内置 .scm 查询脚本的函数类型
// 说明：
// 1. forest 语法库通常附带 tags / highlights / locals / folds 等 scm 规则文件
// 2. 当前仅加载并使用 tags.scm（符号提取规则）
// 3. opts：forest 内部偏好标识（Nvim优先/原生优先等），可传空
// 4. 语法库无查询脚本时，该函数可传 nil
type GetQueryFn func(kind string, opts ...byte) []byte

// Extractor 基于 forest 生态的通用解析提取器（单个语言对应一个实例）
// 使用方式：通过 New() 构造实例，再注册到全局解析器注册表，和内置解析器用法完全一致
type Extractor struct {
	language   string
	extensions []string

	getLang  GetLanguageFn
	getQuery GetQueryFn

	once    sync.Once
	initErr error
	lang    *sitter.Language
	tagsQ   *prequery2.PreparedQuery // nil when grammar ships no tags.scm
}

// New 创建一个基于 forest 的通用解析器实例
// 参数说明：
// getQuery 可传 nil：代表该语法库无 scm 查询脚本，解析会降级为通用遍历器
func New(language string, extensions []string, getLang GetLanguageFn, getQuery GetQueryFn) *Extractor {
	return &Extractor{
		language:   language,
		extensions: extensions,
		getLang:    getLang,
		getQuery:   getQuery,
	}
}

// Language 实现解析器接口：返回当前解析器对应的语言名
func (e *Extractor) Language() string { return e.language }

// Extensions 实现解析器接口：返回当前解析器绑定的文件后缀
func (e *Extractor) Extensions() []string { return e.extensions }

// init 懒加载初始化：仅执行一次
// 1. 加载底层语言指针
// 2. 预编译 tags.scm 查询脚本
// 容错规则：
// 初始化失败会永久缓存错误，后续所有解析请求直接返回错误，
// 避免每次解析都重复执行 CGO 初始化（损坏语法库会严重拖慢索引速度）
func (e *Extractor) init() error {
	e.once.Do(func() {
		ptr := e.getLang()
		if ptr == nil {
			e.initErr = errNilLanguage
			return
		}
		e.lang = sitter.NewLanguage(ptr)

		if e.getQuery != nil {
			pattern := e.getQuery("tags")
			if len(pattern) > 0 {
				q, err := prequery2.NewPreparedQuery(string(pattern), e.lang)
				if err == nil {
					e.tagsQ = q
				}
				// Compile failure is non-fatal: drop to walker.
			}
		}
	})
	return e.initErr
}

// Extract 核心解析方法：解析文件源码并生成图节点、关联边
// 解析产出：
// 1. 固定生成 1 个文件根节点
// 2. 识别定义项：函数、方法、类型、接口、变量、常量、字段、模块 → 生成对应节点
// 3. 基础边：文件节点 → 所有定义节点（定义关系 EdgeDefines）
// 4. 有 tags.scm 时：额外提取调用关系 EdgeCalls
// 5. 导入边：始终扫描 AST 中的导入声明节点生成 EdgeImports + EdgeContains
func (e *Extractor) Extract(filePath string, src []byte) (*basetypes.ExtractionResult, error) {
	if err := e.init(); err != nil {
		return nil, err
	}

	tree, err := prequery2.ParseFile(src, e.lang)
	if err != nil {
		return nil, err
	}
	defer tree.Close()

	root := tree.RootNode()
	result := &basetypes.ExtractionResult{}

	fileNode := &basetypes.Node{
		ID:        basetypes.NodeString(filePath),
		Kind:      basetypes.KindFile,
		Name:      filePath,
		FilePath:  filePath,
		StartLine: 1,
		EndLine:   int(root.EndPoint().Row) + 1,
		Language:  e.language,
	}
	result.Nodes = append(result.Nodes, fileNode)

	if e.tagsQ != nil {
		e.extractByTags(root, src, filePath, fileNode, result)
	} else {
		e.extractByWalker(root, src, filePath, fileNode, result)
	}

	// 补充扫描：查找导入声明（兼容 tags/walker 两条路径）
	// 即使 tags.scm 未捕获导入，也能确保 EdgeImports + EdgeContains 产出
	e.extractImports(root, src, filePath, fileNode, result)

	return result, nil
}

// extractImports 补充扫描 AST 中的导入声明，生成 EdgeImports + EdgeContains
// 独立于 extractByTags/extractByWalker，确保无论哪种路径都能捕获导入关系
func (e *Extractor) extractImports(
	root *sitter.Node, src []byte, filePath string, fileNode *basetypes.Node, result *basetypes.ExtractionResult,
) {
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if classifyKind(e.language, n.Type()) == basetypes.KindImport {
			if importPath := extractImportPathWalker(n, src); importPath != "" {
				emitImportEdgeWalker(filePath, fileNode, importPath, n, result)
			}
			return
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(root)
}

// 编译期校验：确保 Extractor 完整实现 parser.Extractor 接口
var _ basetypes.Extractor = (*Extractor)(nil)
