package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const goReceiverField = "receiver"

// emitGoReceiverParameter keeps the receiver distinct from ordinary positional formals.
func (h *GoHandler) emitGoReceiverParameter(ownerID string, declaration *tsitter.Node, source []byte, emitter *tsemitter.NodeEmitter) {
	if declaration == nil {
		return
	}
	receiver := declaration.ChildByFieldName(goReceiverField)
	if receiver == nil {
		return
	}
	context := &goParamEmitCtx{ownerID: ownerID, src: source, em: emitter, ownerLine: basetypes.SourceLineFromTreeSitterRow(declaration.StartPoint().Row), receiver: true}
	for index := uint32(0); index < receiver.NamedChildCount(); index++ {
		h.emitSingleParam(context, receiver.NamedChild(int(index)))
	}
}
