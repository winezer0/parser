package config

// GrammarSpec 用于定义用户自定义的 Tree-sitter 语法规则配置
// 作用：程序启动时加载外部编译的语法库，补充程序原生未内置支持的编程语言
// 要求：语法库必须是编译后的动态链接库（.so / .dylib / .dll），
// 并且导出标准 Tree-sitter 入口函数 tree_sitter_<language>，编译 ABI 版本需保持兼容
type GrammarSpec struct {
	// Language：当前语法对应的语言名称，也是解析器注册标识
	// 若名称与程序内置语言重复，当前自定义配置会被忽略，优先使用内置解析器
	Language string `mapstructure:"language" yaml:"language"`

	// Library：编译好的语法动态库文件路径
	// 支持相对路径，会基于程序当前工作目录进行解析
	Library string `mapstructure:"library" yaml:"library"`

	// Symbol：自定义 C 语言入口函数名（可选）
	// 不配置时默认规则：tree_sitter_+语言名，非字母数字字符自动替换为下划线
	Symbol string `mapstructure:"symbol" yaml:"symbol,omitempty"`

	// Extensions：该语法关联的文件后缀（必须以 . 开头）
	// 示例：[".foo", ".foobar"]
	// 若后缀已被内置解析器占用，当前自定义后缀会自动跳过
	Extensions []string `mapstructure:"extensions" yaml:"extensions"`
}

// ExtractorPluginSpec 定义外部解析后置插件配置
// 属于可配置化扩展接口，无需修改、重新编译 Gortex 主程序，即可接入自定义解析逻辑
// 匹配后缀的文件会以管道方式调用外部程序：文件内容通过标准输入传递，
// 同时通过环境变量 GORTEX_FILE_PATH 携带文件路径
// 外部程序必须输出指定格式 JSON 结果，格式规范如下：
//
//	{
//	  "nodes": [{"id","kind","name","file_path","start_line","end_line","language","meta":{...}}],
//	  "edges": [{"from","to","kind","file_path","line","meta":{...}}]
//	}
//
// 规则说明：
// 1. 节点类型合法则转为系统标准图节点，关联边转为标准图边；文件根节点必定输出
// 2. 插件进程异常退出、JSON 格式错误、执行超时：降级仅保留文件根节点，索引流程不会中断
// 3. 语言名/文件后缀与内置解析器冲突时，当前插件配置直接跳过，**内置解析器优先级更高**
type ExtractorPluginSpec struct {
	// Language：插件对应的语言注册名称
	// 名称和内置解析器重复时，该插件直接失效
	Language string `mapstructure:"language" yaml:"language"`

	// Extensions：插件关联的文件后缀（必须以 . 开头），例：[".foo"]
	// 后缀已被内置解析器占用时，该后缀对应的插件规则跳过
	Extensions []string `mapstructure:"extensions" yaml:"extensions"`

	// Command：外部插件可执行程序路径（命令主体）
	// 调用时文件内容写入插件标准输入，环境变量 GORTEX_FILE_PATH 携带当前文件路径
	Command string `mapstructure:"command" yaml:"command"`

	// Args：插件程序额外追加的命令行参数（可选）
	Args []string `mapstructure:"args" yaml:"args,omitempty"`

	// TimeoutMs：插件子进程执行超时时间（单位：毫秒）
	// 设为 0 则使用系统默认超时值
	TimeoutMs int `mapstructure:"timeout_ms" yaml:"timeout_ms,omitempty"`
}

// FallbackChunkerSpec 定义**正则降级分块解析器**配置
// 作用：针对项目暂无对应 Tree-sitter 语法库的语言，通过配置正则表达式实现简易代码解析
// 属于纯配置化扩展方案，无需编写 Go 代码，即可提取基础代码符号轮廓
// 工作逻辑：匹配后缀的文件会依次应用所有正则规则；
// 每条正则命中内容后，生成对应类型的图节点（节点类型会做合法性校验），并自动创建文件与节点之间的关联边
// 优先级规则：语言名称、文件后缀若与内置解析器冲突，当前降级规则直接跳过，**内置解析器优先生效**
type FallbackChunkerSpec struct {
	// Language：当前降级解析器注册使用的语言名称
	// 名称和内置解析器重复时，该条配置直接失效
	Language string `mapstructure:"language" yaml:"language"`

	// Extensions：绑定的文件后缀（必须以 . 开头）
	// 若后缀已被内置解析器占用，该后缀对应的降级规则会被跳过
	Extensions []string `mapstructure:"extensions" yaml:"extensions"`

	// Patterns：正则匹配规则列表，会按顺序对文件内容执行扫描匹配
	Patterns []ChunkPattern `mapstructure:"patterns" yaml:"patterns"`
}

// ChunkPattern 降级解析器里的单条正则匹配规则
// 每条正则匹配成功后，会根据指定捕获分组的内容生成对应类型的图节点
type ChunkPattern struct {
	// Kind：生成图节点的类型（例如 function 函数、type 类型等）
	// 如果配置的类型不属于系统合法节点类型，当前规则会直接跳过不生效
	Kind string `mapstructure:"kind" yaml:"kind"`

	// Regex：正则表达式（遵循 Go 语言正则语法）
	// 正则编译失败时，当前整组降级解析规则都会失效
	Regex string `mapstructure:"regex" yaml:"regex"`

	// NameGroup：指定作为节点名称的正则捕获分组下标
	// 默认值为 0，等效使用第 1 个括号捕获组（下标从 1 开始）
	NameGroup int `mapstructure:"name_group" yaml:"name_group,omitempty"`
}
