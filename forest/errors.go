package forest

import "errors"

// 当语法解析器的 GetLanguage 方法返回空指针时，触发该错误
// 该错误会被解析器缓存标记为永久性故障，后续不会再重试解析
var errNilLanguage = errors.New("forest: grammar returned nil language pointer")
