package golang

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestGoTemporalWrapperArgumentOwnership keeps plain wrapper names and parameter evidence aligned.
func TestGoTemporalWrapperArgumentOwnership(t *testing.T) {
	call, src := callExprInFunc(t, `dispatch(input, "Daily")`)
	for _, withParams := range []bool{false, true} {
		spec := tsemitter.EdgeSpec{Meta: map[string]any{}}
		ctx := goAdvancedCallCtx{src: src, callerID: "owner"}
		if withParams {
			ctx.paramNamesByFunc = map[string]map[string]bool{"owner": {"input": true}}
		}
		attachGoTemporalWrapperArgNames(&spec, goDeferredCall{callNode: call, callName: "dispatch"}, ctx)
		if !withParams {
			if len(spec.Meta) != 0 {
				t.Fatalf("invented wrapper args=%v", spec.Meta)
			}
			continue
		}
		if spec.Meta[basetypes.MetaCallee] != "dispatch" || !reflect.DeepEqual(spec.Meta[basetypes.MetaArgNames], []string{"input", "Daily"}) {
			t.Fatalf("wrapper=%v", spec.Meta)
		}
	}
}
