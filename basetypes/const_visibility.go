package basetypes

// 可见性常量，作为 Node.Meta[MetaVisibility] 的规范值。
// 所有语言提取器统一引用此处常量，避免魔法字符串。
const (
	VisibilityPublic    = "public"    // 公开可见
	VisibilityPrivate   = "private"   // 私有可见
	VisibilityProtected = "protected" // 受保护可见
	VisibilityInternal  = "internal"  // 包/模块内部可见
	VisibilityPackage   = "package"   // 包级可见（Go 风格）
)
