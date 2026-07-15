package tsmgr

import (
	"path/filepath"
	"strings"

	"github.com/winezer0/parser/basetypes"
	detect "github.com/winezer0/parser/langmeta/detect"
)

// Registry 注册管理器，维护编程语言、文件后缀、特定文件名与代码提取器之间的映射关系
type Registry struct {
	extractors map[string]basetypes.Extractor // 语言名称 -> 对应提取器
	extMap     map[string]string              // 文件后缀(带小数点) -> 对应语言名称
	nameMap    map[string]string              // 精确匹配文件名(如 Makefile、Dockerfile) -> 对应语言名称
}

// NewRegistry 创建一个空的注册管理器实例
func NewRegistry() *Registry {
	return &Registry{
		extractors: make(map[string]basetypes.Extractor),
		extMap:     make(map[string]string),
		nameMap:    make(map[string]string),
	}
}

// Register 注册提取器，并关联其对应的文件匹配规则
// 遍历提取器配置的匹配项：以小数点开头的视为文件后缀，
// 其余视为完整文件名（如 Makefile、CMakeLists.txt），分别建立映射
func (r *Registry) Register(e basetypes.Extractor) {
	lang := e.Language()
	r.extractors[lang] = e
	for _, s := range e.Extensions() {
		if strings.HasPrefix(s, ".") {
			r.extMap[s] = lang
		} else {
			r.nameMap[s] = lang
		}
	}
}

// GetByLanguage 根据语言名称查询对应的提取器
func (r *Registry) GetByLanguage(lang string) (basetypes.Extractor, bool) {
	e, ok := r.extractors[lang]
	return e, ok
}

// GetByExtension 根据文件后缀查询对应的提取器
// 自动补全开头的小数点，兼容传入不带点的后缀格式
func (r *Registry) GetByExtension(ext string) (basetypes.Extractor, bool) {
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	lang, ok := r.extMap[ext]
	if !ok {
		return nil, false
	}
	return r.extractors[lang], true
}

// DetectLanguage 仅通过文件路径名称判断所属编程语言
// 只依据后缀/固定文件名规则匹配，不读取文件内容，
// 等价于传入空内容的 DetectLanguageContent 方法
func (r *Registry) DetectLanguage(filePath string) (string, bool) {
	return r.DetectLanguageContent(filePath, nil)
}

// DetectLanguageContent 结合文件路径与文件内容判断文件对应的编程语言
// 传入文件内容时可对歧义后缀做进一步区分，识别优先级如下：
// 1. 精确匹配完整文件名（如 Makefile、CMakeLists.txt）
// 2. 复合后缀（如 .blade.php、.html.erb）
// 3. 单一文件后缀（如 .go）；对于 .h、.m 这类多歧义后缀，会读取内容区分 C/C++/Objective-C 等语言
// 4. 无识别后缀时，检测文件首行 #! 解释器指令，根据脚本解释器匹配对应语言
//
// 允许传入空内容，此时仅按文件名规则识别，效果与 DetectLanguage 完全一致
func (r *Registry) DetectLanguageContent(filePath string, content []byte) (string, bool) {
	// 提取纯文件名
	base := filepath.Base(filePath)
	// 1. 优先精确匹配固定文件名
	if lang, ok := r.nameMap[base]; ok {
		return lang, true
	}
	// 2. 匹配复合后缀
	if idx := strings.LastIndex(base, "."); idx > 0 {
		if prev := strings.LastIndex(base[:idx], "."); prev >= 0 {
			if lang, ok := r.extMap[base[prev:]]; ok {
				return lang, true
			}
		}
	}
	// 3. 匹配单一后缀
	ext := filepath.Ext(filePath)
	if lang, ok := r.extMap[ext]; ok {
		// 对存在歧义的后缀，通过文件内容进一步精准识别
		// 模糊的扩展名（.h、.m）会进行内容探测；只有在存在提取器时，才会使用精炼语言。
		if refined, refok := detect.DetectAmbiguousExt(ext, content); refok {
			if _, registered := r.extractors[refined]; registered {
				return refined, true
			}
		}
		return lang, true
	}
	// 4. 后缀无法识别，尝试解析文件头部 #! 解释器行
	if lang, ok := detect.DetectShebang(content); ok {
		if _, registered := r.extractors[lang]; registered {
			return lang, true
		}
	}
	return "", false
}

// SupportedLanguages 返回当前已注册的所有编程语言名称列表
func (r *Registry) SupportedLanguages() []string {
	langs := make([]string, 0, len(r.extractors))
	for lang := range r.extractors {
		langs = append(langs, lang)
	}
	return langs
}

// RegisterAll 将全部内置语言提取器注册到当前 Registry。
// 根据 build tag 选择注册范围：
//   - 默认（slim）：~44 种常见语言
//   - full：264+ 种语言
//
// 与 RegisterAll（包级函数）逻辑一致，作为 Registry 方法提供以便链式调用。
func (r *Registry) RegisterAll() {
	registerLanguages(r)
}
