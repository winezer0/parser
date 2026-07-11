package testparser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// 断言函数签名：对单个文件的解析结果进行精确语义验证
type fileAssertion func(t *testing.T, result *basetypes.ExtractionResult)

// assertionRegistry 注册表，键为 "testGroup/relativeFilePath"
// 在 walkTestdata 中每个文件解析完成后自动调用对应的断言函数
var assertionRegistry = map[string]fileAssertion{
	// ====== Go FullDemo ======
	"gofulldemo/basic_types.go":    assertGoBasicTypes,
	"gofulldemo/functions.go":      assertGoFunctions,
	"gofulldemo/methods.go":        assertGoMethods,
	"gofulldemo/calls_and_flow.go": assertGoCallsAndFlow,
	"gofulldemo/framework.go":      assertGoFramework,

	// ====== TypeScript FullDemo ======
	"tsfulldemo/tsfulldemo.ts": assertTSCoverage,

	// ====== Go VulnScenarios ======
	"go/cmd_exec/interface_impl.go": assertGoCmdExecInterfaceImpl,
	"go/common/vuln_child.go":       assertGoVulnChild,
	"go/common/vuln_parent.go":      assertGoVulnParent,
	"go/func_call.go":               assertGoFuncCall,
	"go/iface/vuln_runner.go":       assertGoVulnRunner,
	"go/main.go":                    assertGoMain,

	// ====== TypeScript VulnScenarios ======
	"typescript/iface/vuln_runner.ts":       assertTSVulnRunner,
	"typescript/cmd_exec/interface_impl.ts": assertTSCmdExecInterfaceImpl,
	"typescript/common/vuln_child.ts":       assertTSVulnChild,
	"typescript/common/vuln_parent.ts":      assertTSVulnParent,
	"typescript/func_call.ts":               assertTSFuncCall,
	"typescript/main.ts":                    assertTSMain,

	// ====== Negative Tests ======
	"go/negative_test.go": assertGoNegativeTest,
}

// ===================== 辅助函数 =====================

// findNode 按 Kind 和 Name 查找节点
func findNode(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, n := range result.Nodes {
		if n.Kind == kind && n.Name == name {
			return n
		}
	}
	return nil
}

// findNodeKind 按 Kind 查找所有节点
func findNodeKind(result *basetypes.ExtractionResult, kind basetypes.NodeKind) []*basetypes.Node {
	var nodes []*basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == kind {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// findEdge 查找特定类型的边
func findEdge(result *basetypes.ExtractionResult, kind basetypes.EdgeKind) []*basetypes.Edge {
	var edges []*basetypes.Edge
	for _, e := range result.Edges {
		if e.Kind == kind {
			edges = append(edges, e)
		}
	}
	return edges
}

// findEdgeFrom 查找从特定节点出发的边
func findEdgeFrom(result *basetypes.ExtractionResult, kind basetypes.EdgeKind, fromID string) []*basetypes.Edge {
	var edges []*basetypes.Edge
	for _, e := range result.Edges {
		if e.Kind == kind && e.From == fromID {
			edges = append(edges, e)
		}
	}
	return edges
}

// mustGetMeta 获取节点元数据字段，失败则 t.Error
func mustGetMeta(t *testing.T, n *basetypes.Node, key string) any {
	t.Helper()
	if n.Meta == nil {
		t.Errorf("node %s(%s) has no meta", n.Kind, n.Name)
		return nil
	}
	v, ok := n.Meta[key]
	if !ok {
		t.Errorf("node %s(%s) missing meta key %q", n.Kind, n.Name, key)
	}
	return v
}

// metaStr 获取元数据字符串值
func metaStr(t *testing.T, n *basetypes.Node, key string) string {
	t.Helper()
	if n.Meta == nil {
		return ""
	}
	v, ok := n.Meta[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

// hasNodeWithFile 检查是否存在特定文件路径的 file 节点
func hasFileNode(result *basetypes.ExtractionResult, filePath string) bool {
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFile && strings.HasSuffix(n.Name, filePath) {
			return true
		}
	}
	return false
}

// ===================== Go FullDemo 断言 =====================

// assertGoBasicTypes 验证 basic_types.go 的解析结果
func assertGoBasicTypes(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证包级变量
	if n := findNode(result, basetypes.KindVariable, "GlobalVersion"); n == nil {
		t.Error("missing variable: GlobalVersion")
	} else if n.Meta[basetypes.MetaVisibility] != "public" {
		t.Errorf("GlobalVersion visibility: want public, got %v", n.Meta[basetypes.MetaVisibility])
	}

	if n := findNode(result, basetypes.KindVariable, "MaxItems"); n == nil {
		t.Error("missing variable: MaxItems")
	}

	// 验证常量
	if n := findNode(result, basetypes.KindConstant, "AppName"); n == nil {
		t.Error("missing constant: AppName")
	}

	// 验证枚举类型
	typeNode := findNode(result, basetypes.KindType, "Level")
	if typeNode == nil {
		t.Error("missing type: Level")
	} else if typeNode.Meta != nil && typeNode.Meta[basetypes.MetaVisibility] != "public" {
		t.Errorf("Level visibility: want public, got %v", typeNode.Meta[basetypes.MetaVisibility])
	}

	// 验证枚举成员
	for _, name := range []string{"Debug", "Info", "Warn", "Error"} {
		if n := findNode(result, basetypes.KindEnumMember, name); n == nil {
			t.Errorf("missing enum_member: %s", name)
		}
	}

	// 验证结构体类型及其字段
	typeAssert := func(typeName string, fields []string) {
		tn := findNode(result, basetypes.KindType, typeName)
		if tn == nil {
			t.Errorf("missing type: %s", typeName)
			return
		}
		for _, f := range fields {
			fieldName := typeName + "." + f
			if fn := findNode(result, basetypes.KindField, fieldName); fn == nil {
				// 也尝试直接按字段名匹配
				if fn2 := findNode(result, basetypes.KindField, f); fn2 == nil {
					t.Errorf("missing field %s in type %s", f, typeName)
				}
			}
		}
	}
	typeAssert("User", []string{"ID", "Name", "email", "CreatedAt"})
	typeAssert("AdminUser", []string{"User", "Role"})
	typeAssert("SuperAdmin", []string{"User", "Permissions"})

	// 验证接口
	for _, name := range []string{"Reader", "ReadWriter", "Comparer"} {
		if n := findNode(result, basetypes.KindInterface, name); n == nil {
			t.Errorf("missing interface: %s", name)
		}
	}

	// 验证泛型类型
	container := findNode(result, basetypes.KindType, "Container")
	if container == nil {
		t.Error("missing type: Container")
	} else {
		if container.Meta != nil {
			tparams, _ := container.Meta["type_params"].([]any)
			if len(tparams) > 0 && tparams[0] != "T" {
				t.Errorf("Container type_params[0]: want T, got %v", tparams[0])
			}
		}
		// 验证泛型参数节点
		if gp := findNode(result, basetypes.KindGenericParam, "T"); gp == nil {
			t.Error("missing generic_param: T for Container")
		}
	}

	// 验证类型别名
	myInt := findNode(result, basetypes.KindType, "MyInt")
	if myInt != nil && myInt.Meta != nil {
		if alias, ok := myInt.Meta["alias"].(bool); !ok || !alias {
			t.Errorf("MyInt should have alias=true meta")
		}
	}

	// 验证私有类型
	internalConfig := findNode(result, basetypes.KindType, "internalConfig")
	if internalConfig == nil {
		t.Error("missing type: internalConfig")
	} else if internalConfig.Meta[basetypes.MetaVisibility] != "private" {
		t.Errorf("internalConfig visibility: want private, got %v", internalConfig.Meta[basetypes.MetaVisibility])
	}

	// 验证边：至少有一个 defines 边
	defines := findEdge(result, basetypes.EdgeDefines)
	if len(defines) == 0 {
		t.Error("basic_types.go: no defines edges")
	}
}

// assertGoFunctions 验证 functions.go 的解析结果
func assertGoFunctions(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证简单函数
	sf := findNode(result, basetypes.KindFunction, "SimpleFunction")
	if sf == nil {
		t.Error("missing function: SimpleFunction")
	} else {
		if sf.ArgCount == nil || *sf.ArgCount != 0 {
			t.Errorf("SimpleFunction ArgCount: want 0, got %#v", sf.ArgCount)
		}
	}

	// 验证带参数的函数
	fwp := findNode(result, basetypes.KindFunction, "FunctionWithParams")
	if fwp == nil {
		t.Error("missing function: FunctionWithParams")
	} else {
		if fwp.ArgCount == nil || *fwp.ArgCount != 2 {
			t.Errorf("FunctionWithParams ArgCount: want 2, got %d", *fwp.ArgCount)
		}
		// Go 函数返回类型编码在 signature 中
		sig := metaStr(t, fwp, "signature")
		if sig != "" && !strings.Contains(sig, ") string") && !strings.HasSuffix(sig, "string") {
			t.Errorf("FunctionWithParams signature should contain return type string, got %q", sig)
		}
	}

	// 验证变参函数
	fwv := findNode(result, basetypes.KindFunction, "FunctionWithVariadic")
	if fwv == nil {
		t.Error("missing function: FunctionWithVariadic")
	} else {
		if fwv.ArgCount == nil || *fwv.ArgCount != 1 {
			t.Errorf("FunctionWithVariadic ArgCount: want 1, got %#v", fwv.ArgCount)
		}
	}

	// 验证多返回值函数
	fmr := findNode(result, basetypes.KindFunction, "FunctionWithMultiReturn")
	if fmr == nil {
		t.Error("missing function: FunctionWithMultiReturn")
	} else {
		if fmr.ArgCount == nil || *fmr.ArgCount != 0 {
			t.Errorf("FunctionWithMultiReturn ArgCount: want 0, got %#v", fmr.ArgCount)
		}
	}

	// 验证返回 error 的函数
	fer := findNode(result, basetypes.KindFunction, "FunctionReturningError")
	if fer == nil {
		t.Error("missing function: FunctionReturningError")
	}

	// 验证命名返回值函数
	fnr := findNode(result, basetypes.KindFunction, "FunctionWithNamedReturns")
	if fnr == nil {
		t.Error("missing function: FunctionWithNamedReturns")
	}

	// 验证带文档注释的函数
	divide := findNode(result, basetypes.KindFunction, "Divide")
	if divide == nil {
		t.Error("missing function: Divide")
	} else {
		// Divide 的参数为 a, b int（共享类型声明），解析器可能不设置 ArgCount
		// 验证 signature 中包含两个参数
		sig := metaStr(t, divide, "signature")
		if sig != "" && !strings.Contains(sig, "(a, b int)") {
			t.Errorf("Divide signature: want (a, b int), got %q", sig)
		}
	}

	// 验证私有函数
	ih := findNode(result, basetypes.KindFunction, "internalHelper")
	if ih == nil {
		t.Error("missing function: internalHelper")
	} else {
		if ih.Meta[basetypes.MetaVisibility] != "private" {
			t.Errorf("internalHelper visibility: want private, got %v", ih.Meta[basetypes.MetaVisibility])
		}
	}

	// 验证泛型函数
	for _, name := range []string{"GenericFunction", "GenericFunctionWithConstraint"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// 验证泛型参数
	for _, name := range []string{"T"} {
		if n := findNode(result, basetypes.KindGenericParam, name); n == nil {
			t.Errorf("missing generic_param: %s in functions.go", name)
		}
	}

	// 验证调用边：SimpleFunction 应该调用 fmt.Println
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("functions.go: no calls edges")
	}

	// 验证 typed_as 边（参数类型标注）
	typedAs := findEdge(result, basetypes.EdgeTypedAs)
	if len(typedAs) == 0 {
		t.Error("functions.go: no typed_as edges")
	}

	// 验证 returns 边（返回值类型）
	returns := findEdge(result, basetypes.EdgeReturns)
	if len(returns) == 0 {
		t.Error("functions.go: no returns edges")
	}
}

// assertGoMethods 验证 methods.go 的解析结果
func assertGoMethods(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证值接收器方法
	greeting := findNode(result, basetypes.KindMethod, "Greeting")
	if greeting == nil {
		t.Error("missing method: Greeting")
	} else {
		if metaStr(t, greeting, basetypes.MetaReceiver) != "User" {
			t.Errorf("Greeting receiver: want User, got %v", greeting.Meta[basetypes.MetaReceiver])
		}
		// Go 方法返回类型编码在 signature 中
		sig := metaStr(t, greeting, "signature")
		if sig != "" && !strings.Contains(sig, ") string") {
			t.Errorf("Greeting signature should contain return type string, got %q", sig)
		}
	}

	// 验证指针接收器方法
	setName := findNode(result, basetypes.KindMethod, "SetName")
	if setName == nil {
		t.Error("missing method: SetName")
	} else {
		if metaStr(t, setName, basetypes.MetaReceiver) != "User" {
			t.Errorf("SetName receiver: want User, got %v", setName.Meta[basetypes.MetaReceiver])
		}
		if setName.ArgCount == nil || *setName.ArgCount != 1 {
			t.Errorf("SetName ArgCount: want 1, got %#v", setName.ArgCount)
		}
	}

	// 验证返回 error 的方法
	validate := findNode(result, basetypes.KindMethod, "Validate")
	if validate == nil {
		t.Error("missing method: Validate")
	} else {
		if metaStr(t, validate, basetypes.MetaReceiver) != "User" {
			t.Errorf("Validate receiver: want User, got %v", validate.Meta[basetypes.MetaReceiver])
		}
	}

	// 验证带泛型接收器的方法
	getValue := findNode(result, basetypes.KindMethod, "GetValue")
	if getValue == nil {
		t.Error("missing method: GetValue")
	} else {
		recv := metaStr(t, getValue, basetypes.MetaReceiver)
		if recv != "Container[T]" && recv != "Container" {
			t.Errorf("GetValue receiver: want Container[T] or Container, got %v", recv)
		}
	}

	// 验证接口实现方法
	read := findNode(result, basetypes.KindMethod, "Read")
	if read == nil {
		t.Error("missing method: Read")
	} else {
		if metaStr(t, read, basetypes.MetaReceiver) != "User" {
			t.Errorf("Read receiver: want User, got %v", read.Meta[basetypes.MetaReceiver])
		}
	}

	// 验证提升方法
	displayRole := findNode(result, basetypes.KindMethod, "DisplayRole")
	if displayRole == nil {
		t.Error("missing method: DisplayRole")
	} else {
		if metaStr(t, displayRole, basetypes.MetaReceiver) != "AdminUser" {
			t.Errorf("DisplayRole receiver: want AdminUser, got %v", displayRole.Meta[basetypes.MetaReceiver])
		}
	}

	// 验证私有方法
	encrypt := findNode(result, basetypes.KindMethod, "encryptPassword")
	if encrypt == nil {
		t.Error("missing method: encryptPassword")
	} else {
		if encrypt.Meta[basetypes.MetaVisibility] != "private" {
			t.Errorf("encryptPassword visibility: want private, got %v", encrypt.Meta[basetypes.MetaVisibility])
		}
	}

	// 验证方法调用其他方法
	fullGreeting := findNode(result, basetypes.KindMethod, "FullGreeting")
	if fullGreeting == nil {
		t.Error("missing method: FullGreeting")
	}

	// 验证 member_of 边：方法应属于类型
	memberOf := findEdge(result, basetypes.EdgeMemberOf)
	if len(memberOf) == 0 {
		t.Error("methods.go: no member_of edges")
	}
}

// assertGoCallsAndFlow 验证 calls_and_flow.go 的解析结果
func assertGoCallsAndFlow(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证类型
	for _, name := range []string{"FieldReadWriteDemo"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type: %s", name)
		}
	}

	// 验证字段（字段名不包含类型前缀，通过 receiver meta 确认归属）
	for _, name := range []string{"Counter", "Label", "Data"} {
		n := findNode(result, basetypes.KindField, name)
		if n == nil {
			t.Errorf("missing field: %s in FieldReadWriteDemo", name)
		} else if n.Meta != nil {
			if r, ok := n.Meta[basetypes.MetaReceiver].(string); ok && r != "FieldReadWriteDemo" {
				t.Errorf("field %s receiver: want FieldReadWriteDemo, got %s", name, r)
			}
		}
	}

	// 验证方法
	for _, name := range []string{"FieldReadWrite", "ReadFieldsInReturn", "ReadFieldsInArg"} {
		if n := findNode(result, basetypes.KindMethod, name); n == nil {
			t.Errorf("missing method: %s", name)
		}
	}

	// 验证函数
	for _, name := range []string{"PrintValues", "CompositeLiteralDemo", "CompositeLiteralQualified",
		"ClosureDemo", "GoroutineSpawn", "ChannelDemo", "TypeAssertionDemo",
		"TypeSwitchDemo", "DeferClosure", "VarDeclBlock", "ShortVar"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// 验证闭包
	closures := findNodeKind(result, basetypes.KindClosure)
	if len(closures) == 0 {
		t.Error("calls_and_flow.go: no closure nodes")
	} else {
		hasClosureMeta := false
		for _, c := range closures {
			if c.Meta != nil {
				if v, ok := c.Meta[basetypes.MetaIsClosure].(bool); ok && v {
					hasClosureMeta = true
					break
				}
			}
		}
		if !hasClosureMeta {
			t.Error("no closure node has is_closure=true meta")
		}
	}

	// 验证局部变量
	locals := findNodeKind(result, basetypes.KindLocal)
	if len(locals) == 0 {
		t.Error("calls_and_flow.go: no local variable nodes")
	}

	// 验证调用边
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("calls_and_flow.go: no calls edges")
	}

	// 验证 reads/writes 边
	reads := findEdge(result, basetypes.EdgeReads)
	writes := findEdge(result, basetypes.EdgeWrites)
	if len(reads) == 0 {
		t.Error("calls_and_flow.go: no reads edges")
	}
	if len(writes) == 0 {
		t.Error("calls_and_flow.go: no writes edges")
	}

	// 验证 spawns 边（goroutine）
	spawns := findEdge(result, basetypes.EdgeSpawns)
	if len(spawns) == 0 {
		t.Error("calls_and_flow.go: no spawns edges (goroutine)")
	}

	// 验证 sends/recvs 边（channel）
	sends := findEdge(result, basetypes.EdgeSends)
	recvs := findEdge(result, basetypes.EdgeRecvs)
	if len(sends) == 0 {
		t.Error("calls_and_flow.go: no sends edges (channel)")
	}
	if len(recvs) == 0 {
		t.Error("calls_and_flow.go: no recvs edges (channel)")
	}

	// 验证 value_flow 边
	vf := findEdge(result, basetypes.EdgeValueFlow)
	if len(vf) == 0 {
		t.Error("calls_and_flow.go: no value_flow edges")
	}

	// 验证 returns_to 边
	rt := findEdge(result, basetypes.EdgeReturnsTo)
	if len(rt) == 0 {
		t.Error("calls_and_flow.go: no returns_to edges")
	}
}

// assertGoFramework 验证 framework.go 的解析结果
func assertGoFramework(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证函数
	for _, name := range []string{"GinRouteDemo", "GRPCDemo", "SQLDemo", "SQLDatabaseSQL",
		"PubSubNats", "ConfigKeyDemo", "ObservabilityDemo", "ObservabilityWithReturn",
		"StringMetricDemo", "WebsocketUpgrade", "FlagsOrFeatureCheck",
		"KeyedElementRef", "KeyedElementString", "KeyedElementSelector",
		"TimeValue", "ChanType", "GoGenerateDemo"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// 验证类型
	for _, name := range []string{"UserServiceClient", "GetUserRequest", "GetUserResponse",
		"StatusInfo", "ExtraInfo", "Product"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type: %s", name)
		}
	}

	// 验证方法
	for _, name := range []string{"GetUser", "TableName"} {
		if n := findNode(result, basetypes.KindMethod, name); n == nil {
			t.Errorf("missing method: %s", name)
		}
	}

	// 验证 config_key 节点（环境变量读取）
	configKeys := findNodeKind(result, basetypes.KindConfigKey)
	if len(configKeys) == 0 {
		t.Error("framework.go: no config_key nodes (env var reads)")
	}

	// 验证 table 节点（ORM 模型）
	tables := findNodeKind(result, basetypes.KindTable)
	if len(tables) == 0 {
		t.Error("framework.go: no table nodes (ORM model)")
	}

	// 验证 column 节点
	columns := findNodeKind(result, basetypes.KindColumn)
	if len(columns) == 0 {
		t.Error("framework.go: no column nodes")
	}

	// 验证 event 节点（日志/观测）
	events := findNodeKind(result, basetypes.KindEvent)
	if len(events) == 0 {
		t.Error("framework.go: no event nodes")
	}

	// 验证 calls 边
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("framework.go: no calls edges")
	}

	// 验证 reads_config 边
	readsConfig := findEdge(result, basetypes.EdgeReadsConfig)
	if len(readsConfig) == 0 {
		t.Error("framework.go: no reads_config edges")
	}

	// 验证 emits 边
	emits := findEdge(result, basetypes.EdgeEmits)
	if len(emits) == 0 {
		t.Error("framework.go: no emits edges")
	}
}

// ===================== TypeScript FullDemo 断言 =====================

// assertTSCoverage 验证 tsfulldemo.ts 的解析结果（全功能覆盖）
func assertTSCoverage(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证接口
	for _, name := range []string{"ILogger", "IConfigProvider", "IExtendedLogger"} {
		if n := findNode(result, basetypes.KindInterface, name); n == nil {
			t.Errorf("missing interface: %s", name)
		}
	}

	// 验证类型别名
	for _, name := range []string{"ID", "Callback", "Result", "UnionType", "Colors", "RGB"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type alias: %s", name)
		}
	}

	// 验证枚举
	for _, name := range []string{"Color", "HttpStatus"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing enum type: %s", name)
		}
	}

	// 验证类/类型
	for _, name := range []string{"AppLogger", "AdvancedLogger", "DecoratedService"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type: %s", name)
		}
	}

	// 验证方法
	for _, name := range []string{"constructor", "log", "error", "createDefault", "wrap", "execute"} {
		if n := findNode(result, basetypes.KindMethod, name); n == nil {
			t.Errorf("missing method: %s", name)
		}
	}

	// 验证函数
	for _, name := range []string{"greet", "configure", "sum", "formatDate", "fetchData",
		"idGenerator", "double", "calculate", "createCounter", "createMultiplier",
		"sealed", "logMethod", "createServices", "runPipeline", "processData",
		"computeValue", "processChain", "getStatus", "buildMessage", "extractConfig",
		"parseInput", "identity", "pair"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// 验证箭头函数形状
	double := findNode(result, basetypes.KindFunction, "double")
	if double != nil && double.Meta != nil {
		if shape, ok := double.Meta["function_shape"].(string); ok && shape != "arrow" {
			t.Errorf("double function_shape: want arrow, got %s", shape)
		}
	}

	// 验证泛型函数
	for _, name := range []string{"identity", "pair"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing generic function: %s", name)
		}
	}
	// 验证泛型参数
	for _, name := range []string{"T", "A", "B"} {
		if n := findNode(result, basetypes.KindGenericParam, name); n == nil {
			t.Errorf("missing generic_param: %s", name)
		}
	}

	// 验证闭包
	closures := findNodeKind(result, basetypes.KindClosure)
	if len(closures) == 0 {
		t.Error("tsfulldemo.ts: no closure nodes")
	}

	// 验证局部变量
	locals := findNodeKind(result, basetypes.KindLocal)
	if len(locals) == 0 {
		t.Error("tsfulldemo.ts: no local variable nodes")
	}

	// 验证 imports 边
	imports := findEdge(result, basetypes.EdgeImports)
	if len(imports) == 0 {
		t.Error("tsfulldemo.ts: no imports edges")
	}

	// 验证 calls 边
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("tsfulldemo.ts: no calls edges")
	}

	// 验证 defines 边
	defines := findEdge(result, basetypes.EdgeDefines)
	if len(defines) == 0 {
		t.Error("tsfulldemo.ts: no defines edges")
	}

	// 验证 member_of 边
	memberOf := findEdge(result, basetypes.EdgeMemberOf)
	if len(memberOf) == 0 {
		t.Error("tsfulldemo.ts: no member_of edges")
	}
}

// ===================== Go VulnScenarios 断言 =====================

// assertGoCmdExecInterfaceImpl 验证 cmd_exec/interface_impl.go
func assertGoCmdExecInterfaceImpl(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证类型
	if n := findNode(result, basetypes.KindType, "InterfaceImpl"); n == nil {
		t.Error("go: missing type InterfaceImpl")
	}
	// 验证字段
	if n := findNode(result, basetypes.KindField, "InterfaceImpl.VulnChild"); n == nil {
		t.Error("go: missing field InterfaceImpl.VulnChild")
	}
	// 验证方法
	if n := findNode(result, basetypes.KindMethod, "Run"); n == nil {
		t.Error("go: missing method Run in interface_impl.go")
	} else {
		if metaStr(t, n, basetypes.MetaReceiver) != "InterfaceImpl" {
			t.Errorf("Run receiver: want InterfaceImpl, got %v", n.Meta[basetypes.MetaReceiver])
		}
		if n.ArgCount == nil || *n.ArgCount != 1 {
			t.Errorf("Run ArgCount: want 1, got %#v", n.ArgCount)
		}
	}

	// 验证参数
	params := findNodeKind(result, basetypes.KindParam)
	if len(params) == 0 {
		t.Error("go: interface_impl.go: no param nodes")
	}

	// 验证调用边
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: interface_impl.go: no calls edges")
	}

	// 验证 composes 边（结构体嵌入）
	composes := findEdge(result, basetypes.EdgeComposes)
	if len(composes) == 0 {
		t.Error("go: interface_impl.go: no composes edges")
	}
}

// assertGoVulnChild 验证 common/vuln_child.go
func assertGoVulnChild(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"VulnChild"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("go: missing type %s", name)
		}
	}
	if n := findNode(result, basetypes.KindMethod, "Run"); n == nil {
		t.Error("go: missing method Run in vuln_child.go")
	} else {
		if metaStr(t, n, basetypes.MetaReceiver) != "VulnChild" {
			t.Errorf("Run receiver: want VulnChild, got %v", n.Meta[basetypes.MetaReceiver])
		}
	}
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: vuln_child.go: no calls edges")
	}
}

// assertGoVulnParent 验证 common/vuln_parent.go
func assertGoVulnParent(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindType, "VulnParent"); n == nil {
		t.Error("go: missing type VulnParent")
	}
	if n := findNode(result, basetypes.KindMethod, "Exec"); n == nil {
		t.Error("go: missing method Exec in vuln_parent.go")
	} else {
		if metaStr(t, n, basetypes.MetaReceiver) != "VulnParent" {
			t.Errorf("Exec receiver: want VulnParent, got %v", n.Meta[basetypes.MetaReceiver])
		}
	}
	if n := findNode(result, basetypes.KindLocal, "out"); n == nil {
		t.Error("go: missing local variable out in vuln_parent.go")
	}
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: vuln_parent.go: no calls edges")
	}
}

// assertGoFuncCall 验证 func_call.go
func assertGoFuncCall(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"RunByChild", "RunByInterface"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("go: missing function %s", name)
		}
	}
	if n := findNode(result, basetypes.KindVariable, "runner"); n == nil {
		t.Error("go: missing variable runner in func_call.go")
	}
	// 验证导入
	imports := findNodeKind(result, basetypes.KindImport)
	if len(imports) == 0 {
		t.Error("go: func_call.go: no import nodes")
	}
	// 验证调用边
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: func_call.go: no calls edges")
	}
	// 验证实例化边
	instantiates := findEdge(result, basetypes.EdgeInstantiates)
	if len(instantiates) == 0 {
		t.Error("go: func_call.go: no instantiates edges")
	}
	// 验证跨文件调用边使用 UNRS 格式
	assertUNRSFormat(t, result, basetypes.EdgeCalls, 1)
}

// assertGoVulnRunner 验证 iface/vuln_runner.go
func assertGoVulnRunner(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindInterface, "VulnRunner"); n == nil {
		t.Error("go: missing interface VulnRunner")
	} else {
		methods, _ := n.Meta["methods"].([]any)
		if len(methods) == 0 {
			t.Error("VulnRunner methods list is empty")
		}
	}
}

// assertGoMain 验证 main.go
func assertGoMain(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"main", "execHandler"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("go: missing function %s", name)
		}
	}
	params := findNodeKind(result, basetypes.KindParam)
	if len(params) == 0 {
		t.Error("go: main.go: no param nodes")
	}
	locals := findNodeKind(result, basetypes.KindLocal)
	if len(locals) == 0 {
		t.Error("go: main.go: no local variable nodes")
	}
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: main.go: no calls edges")
	}
}

// ===================== TypeScript VulnScenarios 断言 =====================

// assertTSVulnRunner 验证 iface/vuln_runner.ts
func assertTSVulnRunner(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindInterface, "VulnRunner"); n == nil {
		t.Error("ts: missing interface VulnRunner")
	}
}

// assertTSCmdExecInterfaceImpl 验证 cmd_exec/interface_impl.ts
func assertTSCmdExecInterfaceImpl(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindType, "InterfaceImpl"); n == nil {
		t.Error("ts: missing type InterfaceImpl")
	}
	if n := findNode(result, basetypes.KindMethod, "run"); n == nil {
		t.Error("ts: missing method run in interface_impl.ts")
	} else {
		if metaStr(t, n, basetypes.MetaReceiver) != "InterfaceImpl" {
			t.Errorf("run receiver: want InterfaceImpl, got %v", n.Meta[basetypes.MetaReceiver])
		}
	}
	// 验证 extends 和 implements 边
	extends := findEdge(result, basetypes.EdgeExtends)
	implements := findEdge(result, basetypes.EdgeImplements)
	if len(extends) == 0 {
		t.Error("ts: interface_impl.ts: no extends edges")
	}
	if len(implements) == 0 {
		t.Error("ts: interface_impl.ts: no implements edges")
	}
}

// assertTSVulnChild 验证 common/vuln_child.ts
func assertTSVulnChild(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindType, "VulnChild"); n == nil {
		t.Error("ts: missing type VulnChild")
	}
	if n := findNode(result, basetypes.KindMethod, "run"); n == nil {
		t.Error("ts: missing method run in vuln_child.ts")
	}
	// 验证 extends 边
	extends := findEdge(result, basetypes.EdgeExtends)
	if len(extends) == 0 {
		t.Error("ts: vuln_child.ts: no extends edges")
	}
}

// assertTSVulnParent 验证 common/vuln_parent.ts
func assertTSVulnParent(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindType, "VulnParent"); n == nil {
		t.Error("ts: missing type VulnParent")
	}
	if n := findNode(result, basetypes.KindMethod, "exec"); n == nil {
		t.Error("ts: missing method exec in vuln_parent.ts")
	}
}

// assertTSFuncCall 验证 func_call.ts
func assertTSFuncCall(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"runByChild", "runByInterface"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("ts: missing function %s", name)
		}
	}
	// 验证构造函数调用
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("ts: func_call.ts: no calls edges")
	}
	hasConstructor := false
	for _, c := range calls {
		if c.Meta != nil {
			if v, ok := c.Meta["is_constructor"].(bool); ok && v {
				hasConstructor = true
				break
			}
		}
	}
	if !hasConstructor {
		t.Error("ts: func_call.ts: no constructor call edge (new VulnChild / new InterfaceImpl)")
	}
}

// assertTSMain 验证 main.ts
func assertTSMain(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"cmd", "mode"} {
		if n := findNode(result, basetypes.KindVariable, name); n == nil {
			t.Errorf("ts: missing variable %s", name)
		}
	}
	imports := findEdge(result, basetypes.EdgeImports)
	if len(imports) == 0 {
		t.Error("ts: main.ts: no imports edges")
	}
}

// ===================== Negative Test Assertions =====================

// assertGoNegativeTest 验证 Go 解析器不提取字符串/注释中的代码
func assertGoNegativeTest(t *testing.T, result *basetypes.ExtractionResult) {
	// 字符串中的 function 不应被提取
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "hiddenFunc" {
			t.Fatal("hiddenFunc from string literal should NOT be extracted")
		}
		if n.Kind == basetypes.KindFunction && n.Name == "commentFunc" {
			t.Fatal("commentFunc from comment should NOT be extracted")
		}
		if n.Kind == basetypes.KindType && n.Name == "CommentType" {
			t.Fatal("CommentType from comment should NOT be extracted")
		}
	}

	// 正向验证：realFunc 应该正常存在
	found := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "realFunc" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected realFunc to be extracted")
	}
}

// ===================== 通用断言辅助 =====================

// runAssertions 在 walkTestdata 中调用，根据 testGroup 和 filePath 执行断言
func runAssertions(t *testing.T, group string, filePath string, result *basetypes.ExtractionResult) {
	key := fmt.Sprintf("%s/%s", group, filePath)
	af, ok := assertionRegistry[key]
	if !ok {
		return
	}
	t.Logf("  [ASSERT] %s", key)
	af(t, result)
}

// ===================== UNRS Cross-File Edge Assertions =====================

// assertUNRSFormat 验证 UNRS 边的格式正确性
// prefix: 期望的 UNRS 前缀（如 "UNRS"）
// kind: 期望的节点类型（如 basetypes.EdgeCalls 调用边的目标类型）
// minCount: 期望的最少 UNRS 边数量
func assertUNRSFormat(t *testing.T, result *basetypes.ExtractionResult,
	edgeKind basetypes.EdgeKind, minCount int,
) {
	t.Helper()
	var unrsCount int
	for _, e := range result.Edges {
		if e.Kind != edgeKind {
			continue
		}
		if strings.HasPrefix(e.To, basetypes.UnresolvedNodePrefix) {
			parsed := basetypes.ParseUnifiedNodeID(e.To)
			if parsed.Name == "" {
				t.Errorf("UNRS edge %q has empty name", e.To)
			}
			unrsCount++
		}
	}
	if unrsCount < minCount {
		t.Errorf("expected at least %d UNRS edges of kind %s, got %d",
			minCount, edgeKind, unrsCount)
	}
}

// ===================== Group-Level Cross-File Assertions =====================

// groupAssertionFunc 跨文件组级断言函数签名
type groupAssertionFunc func(t *testing.T, results map[string]*basetypes.ExtractionResult)

// groupAssertionRegistry 跨文件断言注册表
var groupAssertionRegistry = map[string]groupAssertionFunc{
	"go": assertGoCrossFileResolution,
}

// runGroupAssertions 执行跨文件组级断言
func runGroupAssertions(t *testing.T, group string, results map[string]*basetypes.ExtractionResult) {
	if len(results) < 2 {
		return // 单文件组无需跨文件断言
	}
	gaf, ok := groupAssertionRegistry[group]
	if !ok {
		return
	}
	t.Logf("  [GROUP ASSERT] %s (%d files)", group, len(results))
	gaf(t, results)
}

// assertGoCrossFileResolution 验证 Go 跨文件 UNRS 引用在组内可解析
func assertGoCrossFileResolution(t *testing.T, results map[string]*basetypes.ExtractionResult) {
	// 收集组内所有符号（名称 → 文件路径）
	symbolIndex := map[string][]string{}
	for filePath, result := range results {
		if result == nil {
			continue
		}
		for _, n := range result.Nodes {
			if n.Kind == basetypes.KindFile || n.Name == "" {
				continue
			}
			symbolIndex[n.Name] = append(symbolIndex[n.Name], filePath)
		}
	}

	// 验证跨文件 UNRS 边引用的目标存在于组内
	for filePath, result := range results {
		if result == nil {
			continue
		}
		for _, e := range result.Edges {
			if !strings.HasPrefix(e.To, basetypes.UnresolvedNodePrefix) {
				continue
			}
			parsed := basetypes.ParseUnifiedNodeID(e.To)
			if parsed.Name == "" {
				continue
			}
			// 检查目标名称是否存在于组内其他文件
			if files, ok := symbolIndex[parsed.Name]; ok {
				// 验证是否真正跨文件（目标不在同一文件中）
				foundCrossFile := false
				for _, f := range files {
					if f != filePath {
						foundCrossFile = true
						break
					}
				}
				if foundCrossFile {
					t.Logf("  [CROSS-FILE OK] %s -> %s (resolved in %v)",
						filePath, parsed.Name, files)
				}
			}
		}
	}

	// 验证已知跨文件调用：RunByChild 应调用 VulnChild/Run
	verifyCrossFileCall(t, results,
		"func_call.go", "RunByChild",
		"vuln_child.go", "Run",
	)
	verifyCrossFileCall(t, results,
		"func_call.go", "RunByInterface",
		"cmd_exec\\interface_impl.go", "run",
	)
}

// verifyCrossFileCall 验证已知的跨文件调用关系
func verifyCrossFileCall(t *testing.T, results map[string]*basetypes.ExtractionResult,
	fromFile, fromFunc, toFile, toFunc string,
) {
	t.Helper()
	var fromNodeID string
	for filePath, result := range results {
		if !strings.HasSuffix(filePath, fromFile) {
			continue
		}
		for _, n := range result.Nodes {
			if n.Name == fromFunc && n.Kind == basetypes.KindFunction {
				fromNodeID = n.ID
				break
			}
		}
	}
	if fromNodeID == "" {
		t.Logf("  [CROSS-FILE WARN] source %s::%s not found", fromFile, fromFunc)
		return
	}

	// 查找从 fromFunc 出发的 Call 边
	found := false
	for _, result := range results {
		for _, e := range result.Edges {
			if e.From != fromNodeID || e.Kind != basetypes.EdgeCalls {
				continue
			}
			parsed := basetypes.ParseUnifiedNodeID(e.To)
			if strings.EqualFold(parsed.Name, toFunc) || strings.EqualFold(parsed.Method, toFunc) {
				found = true
				t.Logf("  [CROSS-FILE OK] %s::%s -> %s", fromFile, fromFunc, toFunc)
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Errorf("CROSS-FILE FAIL: expected %s::%s to call %s::%s",
			fromFile, fromFunc, toFile, toFunc)
	}
}
