package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter"
)

// LightweightPipeline 轻量提取流水线
// 为 Forest 等不需要 P0/P2 分离的提取器提供 NodeEmitter 服务，
// 让它们也能使用 MakeEdge、FillPkgNames 等统一基础设施。
//
// 与 ExtractPipeline 的区别：
//   - 无 P0/P2 分离，只有一个 extract 回调
//   - 无 GrammarRouter、Initializable 等可选接口
//   - 自动创建文件节点 + NodeEmitter + FillPkgNames 后处理
type LightweightPipeline struct {
	language   string
	extensions []string
	grammar    *tsitter.Language
	extract    func(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter) error
}

// NewLightweightPipeline 创建轻量提取流水线
//
//	language：语言名称（如 "vue"、"graphql"）
//	extensions：文件后缀列表（如 []string{".vue"}）
//	grammar：tree-sitter 语法对象，nil 表示无语法解析（适用于 XML/自定义解析器，如 MyBatis）
//	extract：用户提取函数，接收 AST root + NodeEmitter，在其中创建节点和边。
//	        grammar 为 nil 时 root 也为 nil，extract 需自行解析源码。
func NewLightweightPipeline(
	language string,
	extensions []string,
	grammar *tsitter.Language,
	extract func(root *tsitter.Node, src []byte, em *basetypes.NodeEmitter) error,
) *LightweightPipeline {
	return &LightweightPipeline{
		language:   language,
		extensions: extensions,
		grammar:    grammar,
		extract:    extract,
	}
}

// Language 实现 basetypes.Extractor 接口
func (p *LightweightPipeline) Language() string { return p.language }

// Extensions 实现 basetypes.Extractor 接口
func (p *LightweightPipeline) Extensions() []string { return p.extensions }

// Extract 实现 basetypes.Extractor 接口
// 流程：语法解析 → 创建文件节点 + NodeEmitter → 用户提取函数 → FillPkgNames 后处理
//
// 当 grammar 为 nil 时跳过 tree-sitter 解析，root 为 nil，extract 函数自行处理源码。
func (p *LightweightPipeline) Extract(filePath string, src []byte) (*basetypes.ExtractionResult, error) {
	result := &basetypes.ExtractionResult{}
	fileNode := &basetypes.Node{
		ID:       filePath,
		Kind:     basetypes.KindFile,
		Name:     filePath,
		FilePath: filePath,
		Language: p.language,
	}
	fileNode.EndLine = 1
	for _, b := range src {
		if b == '\n' {
			fileNode.EndLine++
		}
	}

	result.AddNode(fileNode)
	em := basetypes.NewNodeEmitter(filePath, fileNode.ID, p.language, result)

	var root *tsitter.Node
	if p.grammar != nil {
		tree, err := prequery.ParseFile(src, p.grammar)
		if err != nil {
			return nil, err
		}
		defer tree.Close()
		root = tree.RootNode()

		fileNode.StartLine = 1
		fileNode.EndLine = int(root.EndPoint().Row) + 1
	}

	if err := p.extract(root, src, &em); err != nil {
		return nil, err
	}

	// 统一后处理：填充空 PkgName/QualName
	langutils.FillPkgNames(&em)
	return result, nil
}

// 编译期校验：确保 LightweightPipeline 完整实现 basetypes.Extractor 接口
var _ basetypes.Extractor = (*LightweightPipeline)(nil)
