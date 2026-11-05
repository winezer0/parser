package tsemitter

import (
	"sort"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
)

// locationLoop tracks only actual operations in the current syntactic loop.
type locationLoop struct {
	reads   map[string]LocationAccess
	writes  map[string]struct{}
	limited bool
}

// EnterLoop starts bounded tracking of operations that may recur in a later iteration.
func (values *LocationValues) EnterLoop() {
	values.loops = append(values.loops, &locationLoop{reads: map[string]LocationAccess{}, writes: map[string]struct{}{}})
}

// HasActiveLoop reports whether an operation can recur in a later iteration.
func (values *LocationValues) HasActiveLoop() bool { return len(values.loops) > 0 }

// LeaveLoop adds only candidate backedges from reaching writes made in this loop.
func (values *LocationValues) LeaveLoop() {
	if len(values.loops) == 0 {
		return
	}
	index := len(values.loops) - 1
	loop := values.loops[index]
	values.loops = values.loops[:index]
	reads := make([]string, 0, len(loop.reads))
	for read := range loop.reads {
		reads = append(reads, read)
	}
	sort.Strings(reads)
	for _, read := range reads {
		access := loop.reads[read]
		definitions := values.State.Read(access.Location)
		values.ReportBudget(access)
		for _, definition := range definitions {
			if _, written := loop.writes[definition.ID]; written {
				values.Emit(definition.ID, read, access, values.binding(access, basetypes.ValueAccessRead, true))
			}
		}
	}
}

func (values *LocationValues) recordLoopRead(id string, access LocationAccess) {
	for _, loop := range values.loops {
		if _, exists := loop.reads[id]; exists {
			continue
		}
		if values.loopLimitReached(loop, access) {
			continue
		}
		loop.reads[id] = access
	}
}

func (values *LocationValues) recordLoopWrite(id string, access LocationAccess) {
	for _, loop := range values.loops {
		if _, exists := loop.writes[id]; exists {
			continue
		}
		if values.loopLimitReached(loop, access) {
			continue
		}
		loop.writes[id] = struct{}{}
	}
}

func (values *LocationValues) loopLimitReached(loop *locationLoop, access LocationAccess) bool {
	if len(loop.reads)+len(loop.writes) < valueflow.DefaultLimits().MaxStates {
		return false
	}
	if !loop.limited {
		loop.limited = true
		quality := &values.emitter.Result.Quality
		quality.Truncated = true
		quality.SetOverallStatus(basetypes.StageStatusPartial)
		quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueBindingBudget,
			FilePath: values.emitter.FilePath, Symbol: access.OwnerID,
			Line:   basetypes.SourceLineFromTreeSitterRow(access.Node.StartPoint().Row),
			Column: basetypes.SourceColumnFromTreeSitterColumn(access.Node.StartPoint().Column), Count: 1})
	}
	return true
}
