package forest

import "errors"

// This error is triggered when a grammar parser's GetLanguage method returns a nil pointer.
// The error is cached by the parser as a permanent fault; subsequent parse requests will not retry.
var errNilLanguage = errors.New("forest: grammar returned nil language pointer")
