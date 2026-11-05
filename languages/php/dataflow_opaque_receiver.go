package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

// recordPhpOpaqueReceiver keeps possible receiver mutation at the actual method call.
func (w *phpFlowWalker) recordPhpOpaqueReceiver(target basetypes.ToNode, receiver *tsitter.Node, inputs []string, line, col int) {
	object := w.phpPossibleOpaqueObject(receiver)
	if object == "" {
		return
	}
	access := tsemitter.LocationAccess{Node: receiver, OwnerID: w.ownerID, Conditional: w.controlDepth > 0,
		Assumption: basetypes.ValueAssumptionOpaqueOutput,
		Location:   valueflow.Location{ObjectID: object, OwnerID: w.ownerID, Field: basetypes.ContentStorageField}}
	id := w.locationValues().Write(access, inputs, true)
	node := w.em.Result.NodeByID(id)
	if node == nil {
		return
	}
	node.Meta[basetypes.MetaOutputReceiver] = true
	node.Meta[basetypes.MetaCallLine] = line
	site := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: target, Kind: basetypes.EdgeCalls, Line: line, SourceCol: col})
	node.Meta[basetypes.MetaCallSiteID] = site.Meta[basetypes.MetaCallSiteID]
	node.Meta[basetypes.MetaOccurrenceID] = site.Meta[basetypes.MetaOccurrenceID]
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapOpaqueValueFlow,
		FilePath: w.filePath, Symbol: w.ownerID, NodeID: id, Line: node.StartLine, Column: node.StartCol, Count: 1})
}
