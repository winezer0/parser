package basetypes

// Native callable execution facts distinguish deferred object creation from eager execution.
const (
	MetaCallableExecution            = "callable_execution"
	CallableAsyncDeferred            = "async_deferred"
	CallableAsyncEager               = "async_eager"
	CallableAsyncUnproven            = "async_unproven"
	DiagnosticAsyncExecutionUnproven = "async_execution_unproven"
)
