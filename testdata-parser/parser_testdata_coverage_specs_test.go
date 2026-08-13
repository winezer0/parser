package testparser

import "github.com/winezer0/parser/basetypes"

type projectSpec struct {
	name  string
	files []fixtureFileSpec
}

type fixtureFileSpec struct {
	path     string
	language string
	nodes    []nodeSpec
	edges    []edgeSpec
}

type nodeSpec struct {
	kind  basetypes.NodeKind
	names []string
}

type edgeSpec struct {
	kind   basetypes.EdgeKind
	from   string
	toKind basetypes.NodeKind
	to     string
}

func basedemoProjectSpecs() []projectSpec {
	return []projectSpec{
		{name: "c_lang", files: []fixtureFileSpec{
			{path: "cmd_exec/interface_impl.h", language: "c", nodes: []nodeSpec{{basetypes.KindFunction, []string{"run_impl"}}}, edges: []edgeSpec{{basetypes.EdgeCalls, "run_impl", basetypes.KindFunction, "run_child"}}},
			{path: "common/vuln_child.h", language: "c", nodes: []nodeSpec{{basetypes.KindFunction, []string{"run_child"}}}, edges: []edgeSpec{{basetypes.EdgeCalls, "run_child", basetypes.KindFunction, "exec_cmd"}}},
			{path: "common/vuln_parent.h", language: "c", nodes: []nodeSpec{{basetypes.KindFunction, []string{"exec_cmd"}}}},
			{path: "func_call.c", language: "c", nodes: []nodeSpec{{basetypes.KindFunction, []string{"run_by_child", "run_by_interface"}}, {basetypes.KindImport, []string{"common/vuln_child.h", "cmd_exec/interface_impl.h"}}}},
			{path: "func_call.h", language: "c"},
			{path: "iface/vuln_runner.h", language: "c"},
			{path: "main.c", language: "c", nodes: []nodeSpec{{basetypes.KindFunction, []string{"main"}}, {basetypes.KindImport, []string{"func_call.h", "stdio.h", "string.h"}}}, edges: []edgeSpec{{basetypes.EdgeCalls, "main", basetypes.KindFunction, "printf"}}},
		}},
		{name: "cpp", files: []fixtureFileSpec{
			{path: "cmd_exec/interface_impl.h", language: "cpp", nodes: []nodeSpec{{basetypes.KindType, []string{"InterfaceImpl"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "InterfaceImpl", basetypes.KindType, "VulnChild"}, {basetypes.EdgeExtends, "InterfaceImpl", basetypes.KindType, "VulnRunner"}}},
			{path: "common/vuln_child.h", language: "cpp", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnChild"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "VulnChild", basetypes.KindType, "VulnParent"}}},
			{path: "common/vuln_parent.h", language: "cpp", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnParent"}}, {basetypes.KindMethod, []string{"exec"}}}},
			{path: "func_call.cpp", language: "cpp", nodes: []nodeSpec{{basetypes.KindFunction, []string{"runByChild", "runByInterface", "get_host", "set_port"}}, {basetypes.KindType, []string{"AppConfig"}}, {basetypes.KindField, []string{"host", "port"}}}, edges: []edgeSpec{{basetypes.EdgeReads, "get_host", basetypes.KindField, "host"}, {basetypes.EdgeWrites, "set_port", basetypes.KindField, "port"}}},
			{path: "func_call.h", language: "cpp"},
			{path: "iface/vuln_runner.h", language: "cpp", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnRunner"}}, {basetypes.KindMethod, []string{"run"}}}},
			{path: "main.cpp", language: "cpp", nodes: []nodeSpec{{basetypes.KindFunction, []string{"main"}}}},
		}},
		{name: "csharp", files: []fixtureFileSpec{
			{path: "cmd_exec/InterfaceImpl.cs", language: "csharp", nodes: []nodeSpec{{basetypes.KindType, []string{"InterfaceImpl"}}, {basetypes.KindMethod, []string{"Run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "InterfaceImpl", basetypes.KindType, "VulnChild"}, {basetypes.EdgeImplements, "InterfaceImpl", basetypes.KindInterface, "VulnRunner"}}},
			{path: "common/VulnChild.cs", language: "csharp", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnChild"}}, {basetypes.KindMethod, []string{"Run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "VulnChild", basetypes.KindType, "VulnParent"}}},
			{path: "common/VulnParent.cs", language: "csharp", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnParent"}}, {basetypes.KindMethod, []string{"Exec"}}}},
			{path: "FuncCall.cs", language: "csharp", nodes: []nodeSpec{{basetypes.KindType, []string{"FuncCall", "AppSettings"}}, {basetypes.KindMethod, []string{"RunByChild", "RunByInterface", "GetHost", "SetPort", "GetConfig"}}, {basetypes.KindField, []string{"host", "port"}}}},
			{path: "iface/VulnRunner.cs", language: "csharp", nodes: []nodeSpec{{basetypes.KindInterface, []string{"VulnRunner"}}, {basetypes.KindMethod, []string{"Run"}}}},
			{path: "Program.cs", language: "csharp", nodes: []nodeSpec{{basetypes.KindType, []string{"Program"}}, {basetypes.KindMethod, []string{"Main"}}}},
		}},
		{name: "go", files: []fixtureFileSpec{
			{path: "cmd_exec/interface_impl.go", language: "go", nodes: []nodeSpec{{basetypes.KindType, []string{"InterfaceImpl"}}, {basetypes.KindMethod, []string{"Run"}}}, edges: []edgeSpec{{basetypes.EdgeComposes, "InterfaceImpl", basetypes.KindType, "VulnChild"}}},
			{path: "common/vuln_child.go", language: "go", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnChild"}}, {basetypes.KindMethod, []string{"Run"}}}, edges: []edgeSpec{{basetypes.EdgeComposes, "VulnChild", basetypes.KindType, "VulnParent"}}},
			{path: "common/vuln_parent.go", language: "go", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnParent"}}, {basetypes.KindMethod, []string{"Exec"}}}},
			{path: "func_call.go", language: "go", nodes: []nodeSpec{{basetypes.KindFunction, []string{"RunByChild", "RunByInterface"}}, {basetypes.KindVariable, []string{"runner"}}}, edges: []edgeSpec{{basetypes.EdgeInstantiates, "RunByChild", basetypes.KindType, "VulnChild"}}},
			{path: "iface/vuln_runner.go", language: "go", nodes: []nodeSpec{{basetypes.KindInterface, []string{"VulnRunner"}}}},
			{path: "main.go", language: "go", nodes: []nodeSpec{{basetypes.KindFunction, []string{"main", "execHandler"}}, {basetypes.KindImport, []string{"http"}}}, edges: []edgeSpec{{basetypes.EdgeEmits, "main", basetypes.KindEvent, "/exec"}}},
			{path: "negative_test.go", language: "go", nodes: []nodeSpec{{basetypes.KindFunction, []string{"realFunc"}}}},
		}},
		{name: "java", files: []fixtureFileSpec{
			{path: "Application.java", language: "java", nodes: []nodeSpec{{basetypes.KindType, []string{"Application"}}, {basetypes.KindMethod, []string{"main"}}}},
			{path: "FuncCall.java", language: "java", nodes: []nodeSpec{{basetypes.KindType, []string{"FuncCall"}}, {basetypes.KindMethod, []string{"runByChild", "runByInterface"}}}},
			{path: "cmd_exec/CmdController.java", language: "java", nodes: []nodeSpec{{basetypes.KindType, []string{"CmdController"}}, {basetypes.KindMethod, []string{"exec"}}, {basetypes.KindEvent, []string{"/exec"}}}, edges: []edgeSpec{{basetypes.EdgeRouteDispatches, "/exec", basetypes.KindMethod, "exec"}}},
			{path: "cmd_exec/InterfaceImpl.java", language: "java", nodes: []nodeSpec{{basetypes.KindType, []string{"InterfaceImpl"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "InterfaceImpl", basetypes.KindType, "VulnChild"}, {basetypes.EdgeImplements, "InterfaceImpl", basetypes.KindInterface, "VulnRunner"}}},
			{path: "common/VulnChild.java", language: "java", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnChild"}}, {basetypes.KindMethod, []string{"run"}}}},
			{path: "common/VulnParent.java", language: "java", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnParent"}}, {basetypes.KindMethod, []string{"exec"}}}},
			{path: "field_access/Config.java", language: "java", nodes: []nodeSpec{{basetypes.KindType, []string{"Config"}}, {basetypes.KindMethod, []string{"getHost", "getPort", "setHost", "setPort", "configure"}}, {basetypes.KindField, []string{"host", "port"}}}, edges: []edgeSpec{{basetypes.EdgeReads, "getHost", basetypes.KindField, "host"}, {basetypes.EdgeWrites, "setHost", basetypes.KindField, "host"}}},
			{path: "iface/VulnRunner.java", language: "java", nodes: []nodeSpec{{basetypes.KindInterface, []string{"VulnRunner"}}, {basetypes.KindMethod, []string{"run"}}}},
		}},
		{name: "javascript", files: []fixtureFileSpec{
			{path: "cmd_exec/interface_impl.js", language: "javascript", nodes: []nodeSpec{{basetypes.KindType, []string{"InterfaceImpl"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "InterfaceImpl", basetypes.KindType, "VulnChild"}}},
			{path: "common/vuln_child.js", language: "javascript", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnChild"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "VulnChild", basetypes.KindType, "VulnParent"}}},
			{path: "common/vuln_parent.js", language: "javascript", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnParent"}}, {basetypes.KindMethod, []string{"exec"}}}},
			{path: "func_call.js", language: "javascript", nodes: []nodeSpec{{basetypes.KindFunction, []string{"runByChild", "runByInterface", "useConfig"}}, {basetypes.KindType, []string{"ServiceConfig"}}, {basetypes.KindMethod, []string{"constructor", "getHost", "setPort"}}, {basetypes.KindField, []string{"host", "port"}}}, edges: []edgeSpec{{basetypes.EdgeReads, "getHost", basetypes.KindField, "host"}, {basetypes.EdgeWrites, "setPort", basetypes.KindField, "port"}}},
			{path: "iface/vuln_runner.js", language: "javascript", nodes: []nodeSpec{{basetypes.KindFunction, []string{"run"}}}},
			{path: "main.js", language: "javascript", nodes: []nodeSpec{{basetypes.KindImport, []string{"./func_call"}}}},
		}},
		{name: "kotlin", files: []fixtureFileSpec{
			{path: "FuncCall.kt", language: "kotlin", nodes: []nodeSpec{{basetypes.KindType, []string{"FuncCall"}}, {basetypes.KindMethod, []string{"runByChild", "runByInterface"}}}},
			{path: "cmd_exec/InterfaceImpl.kt", language: "kotlin", nodes: []nodeSpec{{basetypes.KindType, []string{"InterfaceImpl"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "InterfaceImpl", basetypes.KindType, "VulnChild"}, {basetypes.EdgeImplements, "InterfaceImpl", basetypes.KindInterface, "VulnRunner"}}},
			{path: "common/VulnChild.kt", language: "kotlin", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnChild"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "VulnChild", basetypes.KindType, "VulnParent"}}},
			{path: "common/VulnParent.kt", language: "kotlin", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnParent"}}, {basetypes.KindMethod, []string{"exec"}}}},
			{path: "iface/VulnRunner.kt", language: "kotlin", nodes: []nodeSpec{{basetypes.KindInterface, []string{"VulnRunner"}}, {basetypes.KindMethod, []string{"run"}}}},
			{path: "main.kt", language: "kotlin", nodes: []nodeSpec{{basetypes.KindFunction, []string{"main", "getOrElse", "println"}}, {basetypes.KindClosure, []string{"closure@4", "closure@5"}}}},
		}},
		{name: "php", files: []fixtureFileSpec{
			{path: "FuncCall.php", language: "php", nodes: []nodeSpec{{basetypes.KindType, []string{"FuncCall"}}, {basetypes.KindMethod, []string{"runByChild", "runByInterface"}}}},
			{path: "cmd_exec/InterfaceImpl.php", language: "php", nodes: []nodeSpec{{basetypes.KindType, []string{"InterfaceImpl"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "InterfaceImpl", basetypes.KindType, "VulnChild"}, {basetypes.EdgeImplements, "InterfaceImpl", basetypes.KindInterface, "VulnRunner"}}},
			{path: "common/VulnChild.php", language: "php", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnChild"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "VulnChild", basetypes.KindType, "VulnParent"}}},
			{path: "common/VulnParent.php", language: "php", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnParent"}}, {basetypes.KindMethod, []string{"exec"}}, {basetypes.KindFunction, []string{"shell_exec"}}}},
			{path: "iface/VulnRunner.php", language: "php", nodes: []nodeSpec{{basetypes.KindInterface, []string{"VulnRunner"}}}},
			{path: "index.php", language: "php", nodes: []nodeSpec{{basetypes.KindImport, []string{"/FuncCall.php"}}}},
		}},
		{name: "python", files: []fixtureFileSpec{
			{path: "cmd_exec/interface_impl.py", language: "python", nodes: []nodeSpec{{basetypes.KindType, []string{"InterfaceImpl"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "InterfaceImpl", basetypes.KindType, "VulnChild"}}},
			{path: "common/vuln_child.py", language: "python", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnChild"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "VulnChild", basetypes.KindType, "VulnParent"}}},
			{path: "common/vuln_parent.py", language: "python", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnParent"}}, {basetypes.KindMethod, []string{"exec"}}}},
			{path: "func_call.py", language: "python", nodes: []nodeSpec{{basetypes.KindFunction, []string{"run_by_child", "run_by_interface"}}, {basetypes.KindType, []string{"ConfigReader"}}, {basetypes.KindMethod, []string{"__init__", "get_host", "update_port"}}}},
			{path: "iface/vuln_runner.py", language: "python", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnRunner"}}, {basetypes.KindMethod, []string{"run"}}}},
			{path: "main.py", language: "python", nodes: []nodeSpec{{basetypes.KindImport, []string{"func_call", "sys"}}}},
		}},
		{name: "rust", files: []fixtureFileSpec{
			{path: "cmd_exec/interface_impl.rs", language: "rust", nodes: []nodeSpec{{basetypes.KindType, []string{"InterfaceImpl"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeImplements, "InterfaceImpl", basetypes.KindInterface, "VulnRunner"}}},
			{path: "common/vuln_child.rs", language: "rust", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnChild"}}, {basetypes.KindMethod, []string{"run"}}}},
			{path: "common/vuln_parent.rs", language: "rust", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnParent"}}, {basetypes.KindMethod, []string{"exec"}}}},
			{path: "func_call.rs", language: "rust", nodes: []nodeSpec{{basetypes.KindFunction, []string{"run_by_child", "run_by_interface"}}, {basetypes.KindType, []string{"AppConfig"}}, {basetypes.KindMethod, []string{"new", "get_host", "set_port"}}}},
			{path: "iface/vuln_runner.rs", language: "rust", nodes: []nodeSpec{{basetypes.KindInterface, []string{"VulnRunner"}}, {basetypes.KindMethod, []string{"run"}}}},
			{path: "main.rs", language: "rust", nodes: []nodeSpec{{basetypes.KindFunction, []string{"main", "args", "collect", "get", "map", "as_str", "unwrap_or"}}, {basetypes.KindClosure, []string{"closure@10", "closure@11"}}}},
		}},
		{name: "typescript", files: []fixtureFileSpec{
			{path: "cmd_exec/interface_impl.ts", language: "typescript", nodes: []nodeSpec{{basetypes.KindType, []string{"InterfaceImpl"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "InterfaceImpl", basetypes.KindType, "VulnChild"}, {basetypes.EdgeImplements, "InterfaceImpl", basetypes.KindInterface, "VulnRunner"}}},
			{path: "common/vuln_child.ts", language: "typescript", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnChild"}}, {basetypes.KindMethod, []string{"run"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "VulnChild", basetypes.KindType, "VulnParent"}}},
			{path: "common/vuln_parent.ts", language: "typescript", nodes: []nodeSpec{{basetypes.KindType, []string{"VulnParent"}}, {basetypes.KindMethod, []string{"exec"}}}},
			{path: "func_call.ts", language: "typescript", nodes: []nodeSpec{{basetypes.KindFunction, []string{"runByChild", "runByInterface"}}}},
			{path: "iface/vuln_runner.ts", language: "typescript", nodes: []nodeSpec{{basetypes.KindInterface, []string{"VulnRunner"}}}},
			{path: "main.ts", language: "typescript", nodes: []nodeSpec{{basetypes.KindImport, []string{"./func_call"}}}},
		}},
	}
}

func fulldemoProjectSpecs() []projectSpec {
	return []projectSpec{
		{name: "gofulldemo", files: []fixtureFileSpec{
			{path: "basic_types.go", language: "go", nodes: []nodeSpec{{basetypes.KindType, []string{"User", "AdminUser", "SuperAdmin", "Container"}}, {basetypes.KindInterface, []string{"Reader", "ReadWriter", "Comparer"}}, {basetypes.KindGenericParam, []string{"T"}}}, edges: []edgeSpec{{basetypes.EdgeAliases, "MyInt", basetypes.KindType, "int"}}},
			{path: "calls_and_flow.go", language: "go", nodes: []nodeSpec{{basetypes.KindType, []string{"FieldReadWriteDemo"}}, {basetypes.KindMethod, []string{"FieldReadWrite", "ReadFieldsInReturn", "ReadFieldsInArg"}}, {basetypes.KindClosure, []string{"closure@65", "closure@73", "closure@128"}}}, edges: []edgeSpec{{basetypes.EdgeSpawns, "GoroutineSpawn", basetypes.KindClosure, "closure@73"}, {basetypes.EdgeCaptures, "closure@65", basetypes.KindLocal, "count"}}},
			{path: "framework.go", language: "go", nodes: []nodeSpec{{basetypes.KindFunction, []string{"GinRouteDemo", "GRPCDemo", "SQLDemo", "PubSubNats", "ConfigKeyDemo", "ObservabilityDemo"}}, {basetypes.KindType, []string{"Product"}}, {basetypes.KindTable, []string{"products"}}, {basetypes.KindConfigKey, []string{"DB_HOST", "DB_PORT", "FEATURE_NEW_UI"}}}, edges: []edgeSpec{{basetypes.EdgeModelsTable, "Product", basetypes.KindTable, "products"}, {basetypes.EdgeQueries, "SQLDatabaseSQL", basetypes.KindTable, "users"}, {basetypes.EdgeReadsConfig, "ConfigKeyDemo", basetypes.KindConfigKey, "DB_HOST"}}},
			{path: "functions.go", language: "go", nodes: []nodeSpec{{basetypes.KindFunction, []string{"SimpleFunction", "FunctionWithParams", "FunctionWithVariadic", "FunctionWithMultiReturn", "FunctionReturningError", "Divide", "GenericFunction"}}, {basetypes.KindGenericParam, []string{"T"}}}, edges: []edgeSpec{{basetypes.EdgeThrows, "Divide", basetypes.KindType, "error"}}},
			{path: "methods.go", language: "go", nodes: []nodeSpec{{basetypes.KindMethod, []string{"Greeting", "SetName", "Validate", "GetValue", "Read", "DisplayRole", "encryptPassword", "FullGreeting"}}, {basetypes.KindField, []string{"Name"}}}, edges: []edgeSpec{{basetypes.EdgeWrites, "SetName", basetypes.KindField, "Name"}}},
		}},
		{name: "javafulldemo", files: []fixtureFileSpec{{path: "App.java", language: "java", nodes: []nodeSpec{{basetypes.KindInterface, []string{"IRunner", "IConfig", "Transformer"}}, {basetypes.KindType, []string{"BaseRunner", "AdvancedRunner", "App"}}, {basetypes.KindMethod, []string{"run", "get", "transform", "main"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "AdvancedRunner", basetypes.KindType, "BaseRunner"}, {basetypes.EdgeImplements, "AdvancedRunner", basetypes.KindInterface, "IConfig"}}}}},
		{name: "kotlinfulldemo", files: []fixtureFileSpec{{path: "App.kt", language: "kotlin", nodes: []nodeSpec{{basetypes.KindInterface, []string{"Runner", "ConfigProvider"}}, {basetypes.KindType, []string{"BaseRunner", "AdvancedRunner", "Result", "App"}}, {basetypes.KindFunction, []string{"greet", "identity", "makeMultiplier", "main"}}, {basetypes.KindClosure, []string{"closure@43"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "AdvancedRunner", basetypes.KindType, "BaseRunner"}, {basetypes.EdgeImplements, "BaseRunner", basetypes.KindInterface, "Runner"}}}}},
		{name: "pyfulldemo", files: []fixtureFileSpec{{path: "pyfulldemo.py", language: "python", nodes: []nodeSpec{{basetypes.KindFunction, []string{"greet", "add", "make_multiplier", "process_items", "read_config", "transform", "compute", "divide"}}, {basetypes.KindType, []string{"BaseRunner", "AdvancedRunner"}}, {basetypes.KindClosure, []string{"closure@27", "closure@32"}}, {basetypes.KindConfigKey, []string{"APP_MODE"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "AdvancedRunner", basetypes.KindType, "BaseRunner"}, {basetypes.EdgeThrows, "divide", basetypes.KindType, "ValueError"}, {basetypes.EdgeReadsConfig, "read_config", basetypes.KindConfigKey, "APP_MODE"}}}}},
		{name: "tsfulldemo", files: []fixtureFileSpec{{path: "tsfulldemo.ts", language: "typescript", nodes: []nodeSpec{{basetypes.KindInterface, []string{"ILogger", "IConfigProvider", "IExtendedLogger"}}, {basetypes.KindType, []string{"ID", "Callback", "Result", "Color", "HttpStatus", "AppLogger", "AdvancedLogger", "DecoratedService", "Colors", "RGB"}}, {basetypes.KindFunction, []string{"greet", "configure", "sum", "fetchData", "createCounter", "runPipeline", "processData", "identity", "pair"}}, {basetypes.KindGenericParam, []string{"T", "A", "B"}}, {basetypes.KindClosure, []string{"closure@105", "closure@159"}}}, edges: []edgeSpec{{basetypes.EdgeExtends, "AdvancedLogger", basetypes.KindType, "AppLogger"}, {basetypes.EdgeImplements, "AppLogger", basetypes.KindInterface, "ILogger"}}}}},
	}
}
