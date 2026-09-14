package imports

import (
	"path"
	"strings"
	"unicode"

	sitter "github.com/winezer0/parser/tsitter"
)

// PHPIncludePath describes a statically evaluated PHP include/require target.
type PHPIncludePath struct {
	RawExpression  string
	ImportPath     string
	Static         bool
	OutsideProject bool
}

// EvaluatePHPIncludePath evaluates the safe, deterministic subset of PHP path
// expressions used by include, include_once, require, and require_once.
func EvaluatePHPIncludePath(node *sitter.Node, source []byte, currentFile string) PHPIncludePath {
	if node == nil {
		return PHPIncludePath{}
	}
	expression := phpIncludeOperand(node.Content(source))
	value, anchored, ok := evaluatePHPStaticIncludeExpression(expression, currentFile)
	result := PHPIncludePath{RawExpression: expression, Static: ok}
	if !ok {
		return result
	}
	value = strings.ReplaceAll(strings.TrimSpace(value), "\\", "/")
	if value == "" {
		result.Static = false
		return result
	}
	if !anchored && !phpAbsolutePath(value) {
		value = path.Join(path.Dir(strings.ReplaceAll(currentFile, "\\", "/")), value)
	}
	value = path.Clean(value)
	// An absolute value derived from __DIR__/__FILE__ remains local to the
	// current source tree even when standalone parser callers provide an
	// absolute currentFile. A literal absolute include is an external system path.
	result.OutsideProject = (!anchored && phpAbsolutePath(value)) || value == ".." || strings.HasPrefix(value, "../")
	if !result.OutsideProject {
		value = strings.TrimPrefix(value, "./")
	}
	result.ImportPath = value
	return result
}

func phpIncludeOperand(statement string) string {
	statement = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(statement), ";"))
	lower := strings.ToLower(statement)
	for _, keyword := range []string{"require_once", "include_once", "require", "include"} {
		if strings.HasPrefix(lower, keyword) && (len(statement) == len(keyword) || unicode.IsSpace(rune(statement[len(keyword)])) || statement[len(keyword)] == '(') {
			return strings.TrimSpace(statement[len(keyword):])
		}
	}
	return statement
}

func evaluatePHPStaticIncludeExpression(expression, currentFile string) (string, bool, bool) {
	p := phpIncludeExpressionParser{input: expression, currentFile: strings.ReplaceAll(currentFile, "\\", "/")}
	value, anchored, ok := p.parseExpression()
	p.skipSpace()
	return value, anchored, ok && p.pos == len(p.input)
}

type phpIncludeExpressionParser struct {
	input       string
	currentFile string
	pos         int
}

func (p *phpIncludeExpressionParser) parseExpression() (string, bool, bool) {
	value, anchored, ok := p.parseTerm()
	if !ok {
		return "", false, false
	}
	for {
		p.skipSpace()
		if p.pos >= len(p.input) || p.input[p.pos] != '.' {
			return value, anchored, true
		}
		p.pos++
		right, rightAnchored, rightOK := p.parseTerm()
		if !rightOK {
			return "", false, false
		}
		value += right
		anchored = anchored || rightAnchored
	}
}

func (p *phpIncludeExpressionParser) parseTerm() (string, bool, bool) {
	p.skipSpace()
	if p.pos >= len(p.input) {
		return "", false, false
	}
	if p.input[p.pos] == '\'' || p.input[p.pos] == '"' {
		value, ok := p.parseString()
		return value, false, ok
	}
	if p.consumeWord("__DIR__") {
		dir := path.Dir(p.currentFile)
		if dir == "" {
			dir = "."
		}
		return dir, true, true
	}
	if p.consumeWord("__FILE__") {
		return p.currentFile, true, p.currentFile != ""
	}
	if p.consumeWord("DIRECTORY_SEPARATOR") {
		return "/", false, true
	}
	if p.consumeWord("dirname") {
		p.skipSpace()
		if !p.consumeByte('(') {
			return "", false, false
		}
		value, anchored, ok := p.parseExpression()
		levels := 1
		p.skipSpace()
		if p.consumeByte(',') {
			levels = p.parsePositiveInteger()
		}
		p.skipSpace()
		if !ok || levels < 1 || !p.consumeByte(')') {
			return "", false, false
		}
		value = strings.ReplaceAll(value, "\\", "/")
		for index := 0; index < levels; index++ {
			value = path.Dir(value)
		}
		return value, anchored, true
	}
	if p.consumeByte('(') {
		value, anchored, ok := p.parseExpression()
		p.skipSpace()
		if !ok || !p.consumeByte(')') {
			return "", false, false
		}
		return value, anchored, true
	}
	return "", false, false
}

func (p *phpIncludeExpressionParser) parseString() (string, bool) {
	quote := p.input[p.pos]
	p.pos++
	var value strings.Builder
	for p.pos < len(p.input) {
		ch := p.input[p.pos]
		p.pos++
		if ch == quote {
			return value.String(), true
		}
		if quote == '"' && ch == '$' {
			return "", false
		}
		if ch == '\\' && p.pos < len(p.input) {
			next := p.input[p.pos]
			if next == quote || next == '\\' {
				value.WriteByte(next)
				p.pos++
				continue
			}
		}
		value.WriteByte(ch)
	}
	return "", false
}

func (p *phpIncludeExpressionParser) consumeWord(word string) bool {
	p.skipSpace()
	if len(p.input)-p.pos < len(word) || !strings.EqualFold(p.input[p.pos:p.pos+len(word)], word) {
		return false
	}
	end := p.pos + len(word)
	if end < len(p.input) && (unicode.IsLetter(rune(p.input[end])) || unicode.IsDigit(rune(p.input[end])) || p.input[end] == '_') {
		return false
	}
	p.pos = end
	return true
}

func (p *phpIncludeExpressionParser) consumeByte(value byte) bool {
	p.skipSpace()
	if p.pos >= len(p.input) || p.input[p.pos] != value {
		return false
	}
	p.pos++
	return true
}

func (p *phpIncludeExpressionParser) skipSpace() {
	for p.pos < len(p.input) && unicode.IsSpace(rune(p.input[p.pos])) {
		p.pos++
	}
}

func (p *phpIncludeExpressionParser) parsePositiveInteger() int {
	p.skipSpace()
	start := p.pos
	value := 0
	for p.pos < len(p.input) && p.input[p.pos] >= '0' && p.input[p.pos] <= '9' {
		value = value*10 + int(p.input[p.pos]-'0')
		p.pos++
	}
	if p.pos == start {
		return 0
	}
	return value
}

func phpAbsolutePath(value string) bool {
	return strings.HasPrefix(value, "/") || (len(value) >= 3 && unicode.IsLetter(rune(value[0])) && value[1] == ':' && value[2] == '/')
}
