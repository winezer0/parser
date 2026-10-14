package php

import sitter "github.com/winezer0/parser/tsitter"

// Branch-local assignments cannot become evidence in another branch or after a join.
func phpTypeBindingVisibleAt(origin, site *sitter.Node) bool {
	if origin == nil || site == nil {
		return true
	}
	for child := origin; child != nil; child = child.Parent() {
		parent := child.Parent()
		if parent == nil {
			break
		}
		for _, arm := range phpTypeControlArms(parent) {
			if arm.Equal(child) && !phpTypeNodeContains(arm, site) {
				return false
			}
		}
	}
	return true
}

func phpTypeNodeContains(parent, child *sitter.Node) bool {
	return parent != nil && child != nil && parent.StartByte() <= child.StartByte() && parent.EndByte() >= child.EndByte()
}

func phpTypeControlArms(node *sitter.Node) []*sitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "match_expression":
		return phpTypeControlArms(node.ChildByFieldName("body"))
	case "match_block":
		arms := make([]*sitter.Node, 0, node.NamedChildCount())
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child.Type() == "match_conditional_expression" || child.Type() == "match_default_expression" {
				arms = append(arms, child)
			}
		}
		return arms
	case "switch_statement":
		return phpTypeControlArms(node.ChildByFieldName("body"))
	case "switch_block":
		arms := make([]*sitter.Node, 0, node.NamedChildCount())
		for i := 0; i < int(node.NamedChildCount()); i++ {
			child := node.NamedChild(i)
			if child.Type() == "case_statement" || child.Type() == "default_statement" {
				arms = append(arms, child)
			}
		}
		return arms
	case "try_statement":
		if node.NamedChildCount() < 2 {
			return nil
		}
		arms := make([]*sitter.Node, 0, node.NamedChildCount())
		for i := 0; i < int(node.NamedChildCount()); i++ {
			arms = append(arms, node.NamedChild(i))
		}
		return arms
	case "if_statement":
		if node.NamedChildCount() < 2 {
			return nil
		}
		arms := make([]*sitter.Node, 0, node.NamedChildCount()-1)
		for i := 1; i < int(node.NamedChildCount()); i++ {
			arms = append(arms, node.NamedChild(i))
		}
		return arms
	case "while_statement", "for_statement", "foreach_statement", "do_statement":
		arms := make([]*sitter.Node, 0, node.NamedChildCount())
		for i := 0; i < int(node.NamedChildCount()); i++ {
			arms = append(arms, node.NamedChild(i))
		}
		return arms
	default:
		return nil
	}
}

// phpSeedSwitchFallthroughUnknown drops receiver certainty when a previous case
// can reach this case without a terminal break.
func phpSeedSwitchFallthroughUnknown(block *sitter.Node, childIndex int, arm *sitter.Node, scopeIndex int, env *phpTypeEnv) {
	if block == nil || block.Type() != "switch_block" || childIndex == 0 || arm == nil || env == nil {
		return
	}
	previous := block.NamedChild(childIndex - 1)
	if previous == nil || phpSwitchArmTerminates(previous) {
		return
	}
	scope := &env.scopes[scopeIndex]
	touched := make(map[string]bool)
	for _, binding := range scope.bindings {
		if binding.origin != nil && phpTypeNodeContains(previous, binding.origin) {
			touched[binding.name] = true
		}
	}
	for name := range touched {
		scope.bindings = append(scope.bindings, phpTypeBinding{name: name, endByte: arm.StartByte(), origin: arm})
	}
}

// phpSwitchArmTerminates reports a direct terminal break, return, or throw.
func phpSwitchArmTerminates(arm *sitter.Node) bool {
	switch phpSwitchTerminalKind(arm) {
	case "break_statement", "return_statement", "throw_statement", "throw_expression":
		return true
	default:
		return false
	}
}

// phpSwitchArmReturns reports an arm whose final statement cannot reach the join.
func phpSwitchArmReturns(arm *sitter.Node) bool {
	switch phpSwitchTerminalKind(arm) {
	case "return_statement", "throw_statement", "throw_expression":
		return true
	default:
		return false
	}
}

// phpSwitchTerminalKind unwraps the expression statement used for PHP throw.
func phpSwitchTerminalKind(arm *sitter.Node) string {
	if arm == nil || arm.NamedChildCount() == 0 {
		return ""
	}
	last := arm.NamedChild(int(arm.NamedChildCount()) - 1)
	for last != nil && last.NamedChildCount() == 1 && last.Type() == "expression_statement" {
		last = last.NamedChild(0)
	}
	if last == nil {
		return ""
	}
	return last.Type()
}

// phpSeedSwitchEarlierLabelUnknown keeps prior case-label writes uncertain.
func phpSeedSwitchEarlierLabelUnknown(block *sitter.Node, childIndex int, arm *sitter.Node, scopeIndex int, env *phpTypeEnv) {
	if block == nil || block.Type() != "switch_block" || arm == nil || env == nil {
		return
	}
	var labels []*sitter.Node
	for i := 0; i < childIndex; i++ {
		previous := block.NamedChild(i)
		if previous != nil && previous.Type() == "case_statement" {
			labels = append(labels, previous.ChildByFieldName("value"))
		}
	}
	phpSeedUnknownFromConditions(&env.scopes[scopeIndex], labels, arm)
}

// phpSwitchFirstBodyStatement locates the first executable statement in an arm.
func phpSwitchFirstBodyStatement(arm *sitter.Node) *sitter.Node {
	if arm == nil {
		return nil
	}
	label := arm.ChildByFieldName("value")
	for i := 0; i < int(arm.NamedChildCount()); i++ {
		child := arm.NamedChild(i)
		if label != nil && child.EndByte() <= label.EndByte() {
			continue
		}
		return child
	}
	return nil
}

// phpSeedSwitchLabelBodyUnknown accounts for a possibly skipped label write.
func phpSeedSwitchLabelBodyUnknown(arm *sitter.Node, scopeIndex int, env *phpTypeEnv) {
	if arm == nil || arm.Type() != "case_statement" || env == nil {
		return
	}
	phpSeedUnknownFromConditions(&env.scopes[scopeIndex], []*sitter.Node{arm.ChildByFieldName("value")}, phpSwitchFirstBodyStatement(arm))
}

// phpSeedSwitchDefaultUnknown accounts for labels after an early default arm.
func phpSeedSwitchDefaultUnknown(block *sitter.Node, scopeIndex int, env *phpTypeEnv) {
	if block == nil || block.Type() != "switch_block" || env == nil {
		return
	}
	var labels []*sitter.Node
	var fallback *sitter.Node
	for i := 0; i < int(block.NamedChildCount()); i++ {
		arm := block.NamedChild(i)
		switch arm.Type() {
		case "case_statement":
			if fallback != nil {
				labels = append(labels, arm.ChildByFieldName("value"))
			}
		case "default_statement":
			fallback = phpSwitchFirstBodyStatement(arm)
		}
	}
	phpSeedUnknownFromConditions(&env.scopes[scopeIndex], labels, fallback)
}

// phpSeedMatchConditionUnknown preserves uncertainty from potentially skipped
// or short-circuited match conditions at later arms and arm return expressions.
func phpSeedMatchConditionUnknown(parent *sitter.Node, childIndex int, child *sitter.Node, scopeIndex int, env *phpTypeEnv) {
	if parent == nil || child == nil || env == nil {
		return
	}
	var conditions []*sitter.Node
	switch parent.Type() {
	case "match_block":
		for i := 0; i < childIndex; i++ {
			previous := parent.NamedChild(i)
			if previous != nil && previous.Type() == "match_conditional_expression" {
				conditions = append(conditions, previous.ChildByFieldName("conditional_expressions"))
			}
		}
	case "match_conditional_expression":
		if !child.Equal(parent.ChildByFieldName("return_expression")) {
			return
		}
		conditions = append(conditions, parent.ChildByFieldName("conditional_expressions"))
	default:
		return
	}
	phpSeedUnknownFromConditions(&env.scopes[scopeIndex], conditions, child)
}

// phpSeedMatchDefaultUnknown accounts for conditions following a default arm.
// PHP evaluates those conditions before choosing the fallback expression.
func phpSeedMatchDefaultUnknown(block *sitter.Node, scopeIndex int, env *phpTypeEnv) {
	if block == nil || block.Type() != "match_block" || env == nil {
		return
	}
	var conditions []*sitter.Node
	var fallback *sitter.Node
	for i := 0; i < int(block.NamedChildCount()); i++ {
		arm := block.NamedChild(i)
		switch arm.Type() {
		case "match_conditional_expression":
			if fallback != nil {
				conditions = append(conditions, arm.ChildByFieldName("conditional_expressions"))
			}
		case "match_default_expression":
			fallback = arm.ChildByFieldName("return_expression")
		}
	}
	phpSeedUnknownFromConditions(&env.scopes[scopeIndex], conditions, fallback)
}

// phpSeedUnknownFromConditions drops fixed types assigned by match conditions.
func phpSeedUnknownFromConditions(scope *phpTypeScope, conditions []*sitter.Node, site *sitter.Node) {
	if scope == nil || site == nil {
		return
	}
	touched := make(map[string]bool)
	for _, binding := range scope.bindings {
		for _, condition := range conditions {
			if binding.origin != nil && phpTypeNodeContains(condition, binding.origin) {
				touched[binding.name] = true
				break
			}
		}
	}
	for name := range touched {
		scope.bindings = append(scope.bindings, phpTypeBinding{name: name, endByte: site.StartByte(), origin: site})
	}
}

// A catch/finally body may observe an earlier arm before or after its writes.
func phpSeedExceptionalArmUnknown(control, arm *sitter.Node, scopeIndex int, env *phpTypeEnv) {
	if control == nil || control.Type() != "try_statement" || arm == nil || env == nil {
		return
	}
	if arm.Type() != "catch_clause" && arm.Type() != "finally_clause" {
		return
	}
	scope := &env.scopes[scopeIndex]
	touched := make(map[string]bool)
	for _, binding := range scope.bindings {
		if binding.origin != nil && phpTypeNodeContains(control, binding.origin) && binding.endByte <= arm.StartByte() {
			touched[binding.name] = true
		}
	}
	for name := range touched {
		scope.bindings = append(scope.bindings, phpTypeBinding{
			name: name, endByte: arm.StartByte(), origin: arm,
		})
	}
}

// Join a receiver type only when every reachable arm has the same evidence.
func phpJoinTypeControl(node *sitter.Node, scopeIndex int, env *phpTypeEnv) {
	if node != nil && (node.Type() == "switch_block" || node.Type() == "match_block") {
		return
	}
	arms := phpTypeControlArms(node)
	if len(arms) == 0 || env == nil {
		return
	}
	scope := &env.scopes[scopeIndex]
	touched := make(map[string]bool)
	for _, binding := range scope.bindings {
		for _, arm := range arms {
			if binding.origin != nil && phpTypeNodeContains(arm, binding.origin) {
				touched[binding.name] = true
				break
			}
		}
	}
	includeBaseline := node.Type() != "if_statement"
	if node.Type() == "if_statement" {
		includeBaseline = true
		for _, arm := range arms {
			if arm.Type() == "else_clause" {
				includeBaseline = false
				break
			}
		}
	}
	if node.Type() == "switch_statement" {
		for _, arm := range arms {
			if arm.Type() == "default_statement" {
				includeBaseline = false
				break
			}
		}
	}
	if node.Type() == "match_expression" {
		// An unmatched match throws, so it does not reach the join.
		includeBaseline = false
	}
	for name := range touched {
		baseline := env.lookupInScope(name, scopeIndex, arms[0].StartByte(), node)
		joined := ""
		initialized := false
		if includeBaseline {
			joined, initialized = baseline, true
		}
		for _, arm := range arms {
			if node.Type() == "switch_statement" && phpSwitchArmReturns(arm) {
				continue
			}
			armType := env.lookupInScope(name, scopeIndex, arm.EndByte(), arm)
			if !initialized {
				joined, initialized = armType, true
			} else if joined != armType {
				joined = ""
			}
		}
		scope.bindings = append(scope.bindings, phpTypeBinding{
			name: name, typeName: joined, endByte: node.EndByte(), origin: node,
		})
	}
}
