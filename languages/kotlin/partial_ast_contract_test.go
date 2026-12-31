package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	ktdecl "github.com/winezer0/parser/languages/kotlin/declarations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// TestKotlinAbsentSyntaxHasNoSemanticEvidence covers incomplete AST inputs.
func TestKotlinAbsentSyntaxHasNoSemanticEvidence(t *testing.T) {
	var source []byte
	if ktdecl.IsConst(nil, source) {
		t.Fatal("missing property treated as const")
	}
	if ktdecl.PropertyType(nil, source) != "" {
		t.Fatal("missing property has type")
	}
	if value, ok := ktdecl.ConstLiteralValue(nil, source); ok || value != "" {
		t.Fatalf("missing constant = %q/%t", value, ok)
	}
	if delegatedType, isConstructor := ktdecl.DelegationType(nil, source); delegatedType != "" || isConstructor {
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
	if kotlinThisReceiverType(nil, source) != "" || kotlinLocalShadowsField(nil, "x", nil) {
		t.Fatal("missing scope resolves a field")
	}
	if kotlinContainerName(nil, source) != "" || kotlinObjectName(nil, source) != "" || kotlinIsCompanionObject(nil, source) {
		t.Fatal("missing container has identity")
	}
	if kotlinNodeHasChildType(nil, "class_body") || kotlinFindChild(nil, "class_body") != nil {
		t.Fatal("missing node has child")
	}
	if kotlinBranchWritesReceiver(nil, "x", kotlinBranchContext{}) || kotlinBranchExits(nil, source) {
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
	if kotlinReceiverTypeForCall(nil, "p", nil, source, nil) != "" {
		t.Fatal("missing call has receiver type")
	}
	if kotlinReceiverValueType(nil, kotlinBranchContext{}) != "" || kotlinAssignmentMatches(nil, "p", kotlinBranchContext{}) {
		t.Fatal("missing expression has receiver evidence")
	}
	if kotlinNodeContains(nil, nil) || kotlinLocalDeclarationInit(nil) != nil {
		t.Fatal("missing range contains a declaration")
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
	param := &basetypes.Node{Kind: basetypes.KindParam, Name: "value", FilePath: "one.kt", StartLine: 1, StartCol: 1, Language: basetypes.LanguageKotlin}
	param.InitNodeID()
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{
		{ID: "type-a", Kind: basetypes.KindType, Name: "A", FilePath: "one.kt"},
		{ID: "type-b", Kind: basetypes.KindType, Name: "B", FilePath: "other.kt"},
		param,
	}}
	w := &ktFlowWalker{filePath: "one.kt", em: &tsemitter.NodeEmitter{FilePath: "one.kt", Result: result}}
	if !w.isCurrentFileKotlinType("A") || w.isCurrentFileKotlinType("B") || w.isCurrentFileKotlinType("Missing") {
		t.Fatal("file-local type lookup crossed a file boundary")
	}
	if w.kotlinCallSourceToNode("A").NodeKind != basetypes.KindType || w.kotlinCallSourceToNode("B").NodeKind != basetypes.KindFunction {
		t.Fatal("call-source kind ignored file-local evidence")
	}
	if id := w.ensureKotlinParamNode("value", 1, 1); id != param.ID || len(result.Nodes) != 3 || len(result.Edges) != 0 {
		t.Fatalf("existing param was duplicated: nodes=%d edges=%d", len(result.Nodes), len(result.Edges))
	}
	if got := dedupeStrings([]string{"a", "", "b", "a", "b"}); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("deduplicated sources = %#v", got)
	}
}

// TestKotlinFlowMaterializesMissingParameter retains parameter ownership in partial graphs.
func TestKotlinFlowMaterializesMissingParameter(t *testing.T) {
	owner := &basetypes.Node{Kind: basetypes.KindFunction, Name: "run", FilePath: "one.kt", StartLine: 1, Language: basetypes.LanguageKotlin}
	ownerID := owner.InitNodeID()
	result := &basetypes.ExtractionResult{Nodes: []*basetypes.Node{owner}}
	w := &ktFlowWalker{filePath: "one.kt", ownerID: ownerID, em: &tsemitter.NodeEmitter{FilePath: "one.kt", Language: basetypes.LanguageKotlin, Result: result}}
	paramID := w.ensureKotlinParamNode("value", 3, 5)
	var nodeCount, edgeCount int
	for _, node := range result.Nodes {
		if node != nil && node.ID == paramID && node.Name == "value" && node.StartLine == 3 && node.StartCol == 5 {
			nodeCount++
		}
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeParamOf && edge.From == paramID && edge.To == ownerID {
			edgeCount++
		}
	}
	if nodeCount != 1 || edgeCount != 1 {
		t.Fatalf("materialized parameter nodes=%d ownership=%d edges=%+v", nodeCount, edgeCount, result.Edges)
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
	w.emitKotlinAssignment("", "target", nil)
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
}
