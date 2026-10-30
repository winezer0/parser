package basetypes

// ParameterPositionForCall removes an explicit receiver from one-based ordinary argument positions.
// Receiver arguments have a distinct category and do not turn unknown position zero into a slot.
func ParameterPositionForCall(position int, mode string) (parameterPosition int, receiver bool) {
	if !IsKnownParameterIndex(position) {
		return 0, false
	}
	if mode != CallReceiverExplicit {
		return position, false
	}
	index := ZeroBasedParameterIndexFromParameterIndex(position)
	if index == 0 {
		return 0, true
	}
	return index, false
}
