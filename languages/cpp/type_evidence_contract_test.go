package cpp

import "testing"

// TestCppValueTypeEvidence respects known declarations without inventing field or call returns.
func TestCppValueTypeEvidence(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{"receiver", "Box"}, {"unknown", ""}, {"Box", "Box"},
		{"space::Box", "space::Box"}, {"Box::value", "Box"},
		{"receiver.field", ""}, {"receiver.make()", "Item"},
		{"receiver.missing()", ""}, {"unknown.make()", ""},
		{"factory()", ""}, {"42", ""},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			decl, src := cppContractSyntax(t, "auto result = "+tc.expr+";", "init_declarator")
			node := decl.ChildByFieldName("value")
			envs := map[string]cppTypeEnv{"owner": {"receiver": "Box"}}
			types := map[string]bool{"Box": true, "space::Box": true}
			methods := cppMethodIndex{"Box::make": {{id: "make", arity: 0, returnType: "Item"}}}
			if got := resolveCppValueTypeFromNode(node, src, "owner", envs, types, methods); got != tc.want {
				t.Fatalf("type=%q want=%q", got, tc.want)
			}
		})
	}
}

// TestCppFlowReceiverEvidence keeps field types and this bindings scoped to the current owner.
func TestCppFlowReceiverEvidence(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{"receiver", "Box"}, {"backup", "Other"}, {"unknown", "unknown"},
		{"receiver.field", "Item"}, {"receiver.absent", ""},
		{"this", "Owner"}, {"42", ""},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			decl, src := cppContractSyntax(t, "auto result = "+tc.expr+";", "init_declarator")
			walker := cppFlowWalker{src: src, scope: newCppFlowScope(), ownerReceiver: "Owner", localTypeEnv: cppTypeEnv{"backup": "Other"}, fieldIndex: map[string]cppFieldInfo{"Box::field": {id: "field", fieldType: "Item"}}}
			walker.scope.types["receiver"] = "Box"
			if got := walker.resolveExprType(decl.ChildByFieldName("value")); got != tc.want {
				t.Fatalf("receiver type=%q want=%q", got, tc.want)
			}
		})
	}
}
