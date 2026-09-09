package basetypes

import "errors"

// ErrAccessBoundaryInvalid identifies malformed boundary facts or roots.
var ErrAccessBoundaryInvalid = errors.New("invalid access boundary")

// ErrAccessBoundaryStateInvalid identifies a state that is not valid for the current validation stage.
var ErrAccessBoundaryStateInvalid = errors.New("invalid access boundary state")

// ErrAccessBoundaryIdentityIncomplete identifies a persisted boundary lacking required identity facts.
var ErrAccessBoundaryIdentityIncomplete = errors.New("incomplete access boundary identity")

// ErrAccessBoundaryMarker identifies a parser marker that was not materialized before indexing.
var ErrAccessBoundaryMarker = errors.New("unmaterialized access boundary marker")
