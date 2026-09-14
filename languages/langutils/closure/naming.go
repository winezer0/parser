package closure

import "fmt"

const closurePrefix = "closure@"

// MakeClosureName returns the stable generated name used for an anonymous closure node.
func MakeClosureName(line int) string {
	return fmt.Sprintf("%s%d", closurePrefix, line)
}
