package basetypes

// ImportType constants classify import relations by imported object kind.
const (
	ImportTypePackage  = "package"  // Full package import, for example: import "fmt"
	ImportTypeClass    = "class"    // Class import (Java/TS, etc.), for example: import java.util.List
	ImportTypeModule   = "module"   // Module import, for example: python import numpy
	ImportTypeFile     = "file"     // Single-file import, for example: ts import "./utils.ts"
	ImportTypeFunction = "function" // Function-only import, for example: from math import sin
	ImportTypeConstant = "constant" // Constant import, for example: from config import MAX_TIMEOUT
	ImportTypeVariable = "variable" // Variable import, for example: import { userName } from "./user"
)
