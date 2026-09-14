package callsutils

import "strings"

// SplitReceiverCallName separates a receiver and method from a dotted or arrow call name.
func SplitReceiverCallName(name string) (receiver, method string, ok bool) {
	if idx := strings.LastIndex(name, "->"); idx >= 0 {
		return name[:idx], name[idx+2:], true
	}
	if idx := strings.LastIndex(name, "."); idx >= 0 {
		return name[:idx], name[idx+1:], true
	}
	return "", name, false
}

// BuiltinFunctionName normalizes a callable name to its method component when present.
func BuiltinFunctionName(name string) string {
	if _, method, ok := SplitReceiverCallName(name); ok {
		return method
	}
	return strings.TrimSpace(name)
}
