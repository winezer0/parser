package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// TestKotlinAbsentSyntaxHasNoSemanticEvidence covers incomplete AST inputs.
func TestKotlinAbsentSyntaxHasNoSemanticEvidence(t *testing.T) {
	var source []byte
	if kotlinPropertyIsConst(nil, source) {
		t.Fatal("missing property treated as const")
	}
	if kotlinPropertyType(nil, source) != "" {
		t.Fatal("missing property has type")
	}
	if value, ok := kotlinConstLiteralValue(nil, source); ok || value != "" {
		t.Fatalf("missing constant = %q/%t", value, ok)
	}
	if kotlinDelegationTypeResult, isConstructor := kotlinDelegationType(nil, source); kotlinDelegationTypeResult != "" || isConstructor {
		t.Fatal("missing delegation has type")
	}
	if kotlinCompositeTypeNames(nil, source) != nil {
		t.Fatal("missing composite has names")
	}
	if kotlinArgCount(nil, source) != nil {
		t.Fatal("missing signature has arity")
	}
	if kotlinReturnType(nil, source) != "" {
		t.Fatal("missing function has return type")
	}
	if kotlinParameterHasDefault(nil, source) {
		t.Fatal("missing parameter has default")
	}
	if kotlinFunctionReferenceSource := ktUnderlyingCallExpression(nil); kotlinFunctionReferenceSource != nil {
		t.Fatal("missing expression has call")
	}
	if kotlinCallReceiverNode(nil) != nil || kotlinNavigationReceiver(nil) != nil || kotlinFindValueArguments(nil) != nil {
		t.Fatal("missing call has receiver or arguments")
	}
	if kotlinSimpleReceiverName(nil, source) != "" || kotlinNavigationFieldName(nil, source) != "" {
		t.Fatal("missing member has receiver or name")
	}
	if kotlinLocalDeclarationInit(nil) != nil || kotlinConstructorType(nil, source) != "" || kotlinAssignedName(nil, source) != "" {
		t.Fatal("missing local syntax has declaration")
	}
	if kotlinThisReceiverType(nil, source) != "" || kotlinLocalShadowsField(nil, "x", source) {
		t.Fatal("missing scope resolves a field")
	}
	if kotlinContainerName(nil, source) != "" || kotlinObjectName(nil, source) != "" || kotlinIsCompanionObject(nil, source) {
		t.Fatal("missing container has identity")
	}
	if kotlinNodeHasChildType(nil, "class_body") || kotlinFindChild(nil, "class_body") != nil {
		t.Fatal("missing node has child")
	}
	if kotlinBranchWritesReceiver(nil, "x", source) || kotlinBranchExits(nil, source) || kotlinBranchShadowsReceiver(nil, "x", source) {
		t.Fatal("missing branch has effect")
	}
	if kotlinWhenElseEntry(nil, source) {
		t.Fatal("missing when entry is else")
	}
	if kotlinDeclaredTypeRef("").Annotation != basetypes.TypeAnnotationAbsent {
		t.Fatal("missing type has annotation")
	}
	if kotlinParamNames(nil, source) != nil || len(kotlinWhereBounds(nil, source)) != 0 {
		t.Fatal("missing signature has parameters or bounds")
	}
	if kotlinParameterName(nil, source) != "" || kotlinParameterTypeName(nil, source) != "" {
		t.Fatal("missing formal parameter has identity or type")
	}
	if kotlinReceiverTypeForCall(nil, "p", nil, source) != "" {
		t.Fatal("missing call has receiver type")
	}
	if typ, found := kotlinControlReceiverType(nil, "p", nil, source); found || typ != "" {
		t.Fatal("missing control scope binds receiver")
	}
	if typ, found := kotlinLocalReceiverType(nil, nil, "p", nil, source); found || typ != "" {
		t.Fatal("missing local scope binds receiver")
	}
	if kotlinNodeContains(nil, nil) || kotlinLocalDeclarationInit(nil) != nil {
		t.Fatal("missing range contains a declaration")
	}
	if name, typ := kotlinLocalDeclaration(nil, nil, source); name != "" || typ != "" {
		t.Fatal("missing local has a declared type")
	}
	if writes, reads := findKotlinAssignmentTargets(nil, source, 0); len(writes) != 0 || len(reads) != 0 {
		t.Fatal("missing syntax has field access")
	}
	if isKotlinCallTargetNavigationNode(nil) || isKotlinAssignmentTarget(nil) {
		t.Fatal("missing expression is a call or assignment target")
	}
	if call, receiver, field := parseKotlinNavExpr(nil, source); call || receiver != "" || field != "" {
		t.Fatal("missing navigation has member evidence")
	}
	if kotlinArgCountByName(nil, "", "f") != nil || findEnclosingFunc(nil, 1) != "" {
		t.Fatal("missing callable index has identity")
	}
	if kotlinFieldOwnerAt(nil, nil, "fallback") != "fallback" {
		t.Fatal("missing AST changed field owner")
	}
	if findSpringAnnotatedClass(nil) != nil || findSpringAnnotatedMethod(nil) != nil || kotlinStaticAnnotationString(nil, source, "path") != "" || kotlinStaticRequestMethod(nil, source) != "" {
		t.Fatal("missing annotation produced Spring evidence")
	}
	if ktorCallArguments(nil) != nil || extractKtorRouteHandler(nil, source) != "" || isKtorHTTPMethod("route") {
		t.Fatal("missing or unrelated call produced Ktor evidence")
	}
	if key, mechanism := kotlinDynamicCallKey(nil, "invoke", source); key != "" || mechanism != "" {
		t.Fatal("missing reflection call produced dynamic evidence")
	}
	if hasKtorRoutingImport(nil, source) {
		t.Fatal("missing file has Ktor import")
	}
	visited := false
	walkKtorNodes(nil, func(*sitter.Node) bool { visited = true; return true })
	if visited {
		t.Fatal("missing Ktor tree was visited")
	}
	if kotlinImportModulePath("pkg.Factory", "Other") != "pkg.Factory" || parseKotlinImport("import ").path != "" {
		t.Fatal("partial import was rewritten into a binding")
	}
}

// TestKotlinFileLocalCallableEvidence preserves exact file identity and deduplication.
func TestKotlinFileLocalCallableEvidence(t *testing.T) {
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "type-a", Kind: basetypes.KindType, Name: "A", FilePath: "one.kt"},
		{ID: "type-b", Kind: basetypes.KindType, Name: "B", FilePath: "other.kt"},
		{ID: "param-a", Kind: basetypes.KindParam, Name: "value", FilePath: "one.kt"},
	}}
	w := &ktFlowWalker{filePath: "one.kt", em: &tsemitter.NodeEmitter{FilePath: "one.kt", Result: result}}
	if !w.isCurrentFileKotlinType("A") || w.isCurrentFileKotlinType("B") || w.isCurrentFileKotlinType("Missing") {
		t.Fatal("file-local type lookup crossed a file boundary")
	}
	if w.kotlinCallSourceToNode("A").NodeKind != basetypes.KindType || w.kotlinCallSourceToNode("B").NodeKind != basetypes.KindFunction {
		t.Fatal("call-source kind ignored file-local evidence")
	}
	w.ensureKotlinParamNode("param-a", "value", 1, 1)
	if len(result.Nodes) != 3 || len(result.Edges) != 0 {
		t.Fatalf("existing param was duplicated: nodes=%d edges=%d", len(result.Nodes), len(result.Edges))
	}
	if got := dedupeStrings([]string{"a", "", "b", "a", "b"}); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("deduplicated sources = %#v", got)
	}
}

// TestKotlinFlowMaterializesMissingParameter retains parameter ownership in partial graphs.
func TestKotlinFlowMaterializesMissingParameter(t *testing.T) {
	ownerID := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "run", FilePath: "one.kt", StartLine: 1, Language: basetypes.LanguageKotlin, IsResolved: true}.ToNodeID()
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{{ID: ownerID, Kind: basetypes.KindFunction, Name: "run", FilePath: "one.kt"}}}
	w := &ktFlowWalker{filePath: "one.kt", ownerID: ownerID, em: &tsemitter.NodeEmitter{FilePath: "one.kt", Language: basetypes.LanguageKotlin, Result: result}}
	w.ensureKotlinParamNode("param", "value", 3, 5)
	var nodeCount, edgeCount int
	for _, node := range result.Nodes {
		if node != nil && node.ID == "param" && node.Name == "value" && node.StartLine == 3 && node.StartCol == 5 {
			nodeCount++
		}
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeParamOf && edge.From == "param" && edge.To == ownerID {
			edgeCount++
		}
	}
	if nodeCount != 1 || edgeCount != 1 {
		t.Fatalf("materialized parameter nodes=%d ownership=%d edge=%+v", nodeCount, edgeCount, result.Edges[0])
	}
}

// TestKotlinAbsentFlowExpressionsDoNotCreateFacts keeps partial bodies inert.
func TestKotlinAbsentFlowExpressionsDoNotCreateFacts(t *testing.T) {
	w := &ktFlowWalker{scope: newKtFlowScope(), mode: ktFlowFull}
	if w.exprSources(nil) != nil || w.simpleExprSources(nil) != nil || w.flowSources(nil) != nil {
		t.Fatal("missing expression has value-flow source")
	}
	if w.kotlinWhenSources(nil) != nil {
		t.Fatal("missing when expression has branch source")
	}
	if isKotlinBaseSource(nil) || w.isSimpleFlowRoot(nil) {
		t.Fatal("missing expression is a complete base source")
	}
	if field, receiver := w.resolveKotlinFieldAccess(nil); field.id != "" || receiver != "" {
		t.Fatal("missing field access resolves")
	}
	if w.resolveKotlinExprType(nil) != "" || w.kotlinAssignedFieldID(nil, "x") != "" {
		t.Fatal("missing expression has type or assigned field")
	}
	if w.findKotlinPropertyInitExpr(nil) != nil || w.kotlinAssignTargetName(nil) != "" || w.isKotlinDirectAssignIdentifier(nil) {
		t.Fatal("missing property has initializer or target")
	}
	if access := w.extractKotlinAssignFieldAccess(nil); access.receiver != nil || access.fieldName != "" {
		t.Fatal("missing assignment has field target")
	}
	if w.kotlinValueArgumentExpr(nil) != nil || w.isKotlinCallTargetNavigation(nil) {
		t.Fatal("missing call has argument or navigation")
	}
	w.handleKotlinPropertyDeclaration(nil)
	w.handleKotlinAssignment(nil)
	w.handleKotlinCall(nil)
	w.handleKotlinNavigationExpression(nil)
	w.handleKotlinJumpExpression(nil)
	w.emitKotlinValueFlow("", "target", 1)
	new(KtHandler).emitKotlinDynamicCall(nil, kotlinDeferredCall{}, "")
}

// TestKotlinDynamicCallNeedsCompleteQuotedKey prevents partial reflection evidence.
func TestKotlinDynamicCallNeedsCompleteQuotedKey(t *testing.T) {
	for _, expression := range []string{
		`target.invoke()`, `getMethod().invoke()`, `getMethod(name).invoke()`,
		`getMethod("unfinished).invoke()`, `getMethod("").invoke()`,
		`getMethod("\q").invoke()`,
	} {
		if key, ok := quotedCallArgument(expression, "getMethod("); ok || key != "" {
			t.Errorf("incomplete reflection expression %q produced %q/%t", expression, key, ok)
		}
	}
	if key, ok := quotedCallArgument(`getDeclaredMethod("run").invoke()`, "getDeclaredMethod("); !ok || key != "run" {
		t.Fatalf("complete quoted key = %q/%t", key, ok)
	}
}

// TestKotlinTypeNameEvidence keeps uppercase symbols distinct from locals.
func TestKotlinTypeNameEvidence(t *testing.T) {
	for _, name := range []string{"Factory", " Éclair"} {
		if !kotlinLooksLikeTypeName(name) {
			t.Fatalf("type %q was classified as local", name)
		}
	}
	for _, name := range []string{"", "  ", "factory", "value"} {
		if kotlinLooksLikeTypeName(name) {
			t.Fatalf("local %q was classified as type", name)
		}
	}
	if !isKotlinBuiltinName("println") || isKotlinBuiltinName("userPrint") {
		t.Fatal("builtin filter confused user function")
	}
}
