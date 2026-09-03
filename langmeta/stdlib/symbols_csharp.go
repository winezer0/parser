package stdlib

import "github.com/winezer0/parser/basetypes"

var standardFunctionsCSharp []Function

var standardFactoriesCSharp []Factory

var standardMethodsCSharp = []Method{
	{Language: basetypes.LanguageCSharp, PackagePath: "System.Diagnostics", ReceiverType: "Process", Name: "Start", Kind: basetypes.KindMethod},
	{Language: basetypes.LanguageCSharp, PackagePath: "System", ReceiverType: "Type", Name: "GetType", Kind: basetypes.KindMethod},
	{Language: basetypes.LanguageCSharp, PackagePath: "System.Reflection", ReceiverType: "MethodInfo", Name: "Invoke", Kind: basetypes.KindMethod},
	{Language: basetypes.LanguageCSharp, PackagePath: "System.Runtime.Serialization.Formatters.Binary", ReceiverType: "BinaryFormatter", Name: "Deserialize", Kind: basetypes.KindMethod},
	{Language: basetypes.LanguageCSharp, PackagePath: "System.IO", ReceiverType: "File", Name: "ReadAllBytes", Kind: basetypes.KindMethod},
	{Language: basetypes.LanguageCSharp, PackagePath: "System.IO", ReceiverType: "File", Name: "WriteAllBytes", Kind: basetypes.KindMethod},
	{Language: basetypes.LanguageCSharp, PackagePath: "System.IO", ReceiverType: "File", Name: "ReadAllText", Kind: basetypes.KindMethod},
	{Language: basetypes.LanguageCSharp, PackagePath: "System.IO", ReceiverType: "File", Name: "WriteAllText", Kind: basetypes.KindMethod},
	{Language: basetypes.LanguageCSharp, PackagePath: "System.IO", ReceiverType: "StreamReader", Name: "ReadToEnd", Kind: basetypes.KindMethod},
	{Language: basetypes.LanguageCSharp, PackagePath: "System.Data.SqlClient", ReceiverType: "SqlCommand", Name: "ExecuteNonQuery", Kind: basetypes.KindMethod},
	{Language: basetypes.LanguageCSharp, PackagePath: "System.Data.SqlClient", ReceiverType: "SqlConnection", Name: "Open", Kind: basetypes.KindMethod},
}
