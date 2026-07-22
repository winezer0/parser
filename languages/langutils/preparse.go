package langutils

// BlankConditionalDirectives replaces C-family conditional compilation directive lines with spaces.
// It preserves every byte offset and newline character.
func BlankConditionalDirectives(src []byte) []byte {
	out := make([]byte, len(src))
	copy(out, src)
	for i, n := 0, len(out); i < n; {
		lineStart := i
		j := i
		for j < n && out[j] != '\n' {
			j++
		}
		if isConditionalDirectiveLine(out[lineStart:j]) {
			for k := lineStart; k < j; k++ {
				out[k] = ' '
			}
		}
		if j < n {
			i = j + 1
		} else {
			i = j
		}
	}
	return out
}

func isConditionalDirectiveLine(line []byte) bool {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	if i >= len(line) || line[i] != '#' {
		return false
	}
	i++
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	kwStart := i
	for i < len(line) && isPreprocIdentByte(line[i]) {
		i++
	}
	switch string(line[kwStart:i]) {
	case "if", "elif", "else", "endif":
		return true
	}
	return false
}

func isPreprocIdentByte(b byte) bool {
	return b == '_' ||
		(b >= 'a' && b <= 'z') ||
		(b >= 'A' && b <= 'Z') ||
		(b >= '0' && b <= '9')
}
