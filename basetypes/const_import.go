package basetypes

// ImportType 导入关系细分类型常量，区分不同导入对象
const (
	ImportTypePackage  = "package"  // 完整包导入，示例：import "fmt"
	ImportTypeClass    = "class"    // 类导入(Java/TS等)，示例：import java.util.List
	ImportTypeModule   = "module"   // 模块导入，示例：python import numpy
	ImportTypeFile     = "file"     // 单文件导入，示例：ts import "./utils.ts"
	ImportTypeFunction = "function" // 函数单独导入，示例：from math import sin
	ImportTypeConstant = "constant" // 常量导入，示例：from config import MAX_TIMEOUT
	ImportTypeVariable = "variable" // 变量导入，示例：import { userName } from "./user"
)
