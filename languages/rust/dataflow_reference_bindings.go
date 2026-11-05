package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

// bindRsReference keeps lexical reference identity separate from conservative content roots.
func (w *rsFlowWalker) bindRsReference(target string, expression *tsitter.Node, previousRoot string, declaration bool) {
	value := expression.ChildByFieldName(operationValueField)
	source := w.locationBinding(value)
	if source == "" && expression.NamedChildCount() == 1 {
		value = expression.NamedChild(0)
		source = w.locationBinding(value)
	}
	mutable := sourceReferenceMode(expression, w.src) == basetypes.ReferenceReadWrite
	if source == "" && mutable && w.bindRsProjectedReference(target, value, expression, previousRoot, declaration) {
		return
	}
	if source == "" {
		if mutable {
			w.rsUnknownMutableTarget(expression)
		}
		w.locationValues().BindObject(target, "", w.ownerID, expression)
		delete(w.locationKinds, target)
		return
	}
	if mutable && w.controlDepth > 0 && !declaration && previousRoot != "" {
		object := w.rsMutableContentObject(source)
		w.rsJoinContentRoots(previousRoot, object, expression)
		w.rsSetContentRoot(target, object)
	}
	w.locationValues().BindConditionalObject(target, w.locationValues().ObjectID(source), w.ownerID, tsemitter.LocationAccess{Node: expression, Conditional: w.controlDepth > 0})
	w.locationKinds[target] = rsLocationBorrow
	if mutable {
		w.locationKinds[target] = rsLocationMutableBorrow
	}
}

// bindRsProjectedReference records an actual mutable field or slice root without equating its indices.
func (w *rsFlowWalker) bindRsProjectedReference(target string, value, expression *tsitter.Node, previousRoot string, declaration bool) bool {
	object := w.rsMutableArgumentObject(value)
	if object == "" {
		return false
	}
	w.rsTrackAssignedContentRoot(target, previousRoot, object, expression, declaration)
	w.locationKinds[target] = rsLocationMutableBorrow
	w.locationValues().BindObject(target, "", w.ownerID, expression)
	return true
}

// rsTrackAssignedContentRoot retains both known alternatives for conditional assignments.
func (w *rsFlowWalker) rsTrackAssignedContentRoot(target, previous, object string, expression *tsitter.Node, declaration bool) {
	if w.controlDepth > 0 && !declaration {
		if previous == "" {
			w.rsUnknownMutableTarget(expression)
		} else {
			w.rsJoinContentRoots(previous, object, expression)
		}
	}
	w.rsSetContentRoot(target, object)
}

// rsSetContentRoot is only used for candidate content effects, not exact indexed locations.
func (w *rsFlowWalker) rsSetContentRoot(target, object string) {
	if w.locationContentRoots == nil {
		w.locationContentRoots = make(map[string]string)
	}
	w.locationContentRoots[target] = object
}

// rsJoinContentRoots retains branch alternatives within the shared alias budget.
func (w *rsFlowWalker) rsJoinContentRoots(previous, object string, expression *tsitter.Node) {
	w.locationValues().State.JoinObjects(w.ownerID, previous, object)
	w.locationValues().ReportBudget(tsemitter.LocationAccess{Node: expression, OwnerID: w.ownerID})
}
