package langutils

import (
	"bytes"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// docMaxLen caps the stored doc comment length. 400 chars covers a
// typical first paragraph (~80 tokens) without bloating GCX1 responses.
const docMaxLen = 400

// DocCommentLang controls the prefix stripping rules applied by helper functions
type DocCommentLang int

const (
	// DocLangSlashSlash strips leading "//" (and optional whitespace)
	// Available for Go, JavaScript, TypeScript, Rust (///, //!), C/C++,
	// C#, Swift, Dart, Kotlin, Scala line comments
	DocLangSlashSlash DocCommentLang = iota
	// DocLangBlockStar handles JSDoc/Javadoc/PHPDoc style /** ... */ blocks
	DocLangBlockStar
	// DocLangHash strips leading "#" (and optional whitespace)
	// Available for Python, Ruby, Bash, R, Makefile
	DocLangHash
	// DocLangCSharpXML strips C# XML document markup
	DocLangCSharpXML
	// DocLangDashDash strips leading "--"
	// Available for Lua, SQL, Haskell, Ada
	DocLangDashDash
)

// docWrapperKeywords is the leading tag for the "wrapper" line between the documentation comment and the actual declaration
var docWrapperKeywords = []string{
	"export", "export default", "default",
	"public", "private", "protected", "internal", "pub",
	"module.exports", "abstract", "final",
}

// IsDocWrapperLine determines whether the non-comment line is a declaration wrapper
func IsDocWrapperLine(trimmed []byte) bool {
	if len(trimmed) == 0 {
		return false
	}
	if trimmed[0] == '@' {
		return true
	}
	s := string(trimmed)
	for _, w := range docWrapperKeywords {
		if s == w || strings.HasPrefix(s, w+" ") {
			return true
		}
	}
	return false
}

// ExtractDocAbove traverses upward from startRow0 to collect consecutive comment lines,
// and returns the first paragraph as a single line, truncated to docMaxLen
func ExtractDocAbove(src []byte, startRow0 int, lang DocCommentLang) string {
	if startRow0 <= 0 || len(src) == 0 {
		return ""
	}
	end := docScanEnd(src, startRow0)
	if end < 0 {
		return ""
	}

	state := docScanState{collected: make([]string, 0, 8)}
	for end >= 0 {
		prev := bytes.LastIndexByte(src[:end], '\n')
		line := bytes.TrimRight(src[prev+1:end], "\r")
		trimmed := bytes.TrimSpace(line)
		end = prev
		if scanDocLine(trimmed, lang, &state) == docScanDone {
			break
		}
	}

	if len(state.collected) == 0 {
		return ""
	}
	for i, j := 0, len(state.collected)-1; i < j; i, j = i+1, j-1 {
		state.collected[i], state.collected[j] = state.collected[j], state.collected[i]
	}
	return firstParagraph(state.collected)
}

type docScanDecision int

const (
	docScanContinue docScanDecision = iota
	docScanDone
)

var (
	docSlashSlash  = []byte("//")
	docHash        = []byte("#")
	docTripleSlash = []byte("///")
	docBlockEnd    = []byte("*/")
	docBlockStart  = []byte("/**")
	docDashDash    = []byte("--")
)

// docScanState saves document comment upward scan state
type docScanState struct {
	collected []string
	inBlock   bool
}

// docScanEnd calculates the scanning starting point above startRow0 and maintains the original row number scanning rules
func docScanEnd(src []byte, startRow0 int) int {
	end := -1
	row := 0
	for i := 0; i < len(src); i++ {
		if src[i] != '\n' {
			continue
		}
		row++
		end = i
		if row == startRow0 {
			break
		}
	}
	return end
}

// scanDocLine processes a line of candidate document comments according to language rules
func scanDocLine(trimmed []byte, lang DocCommentLang, state *docScanState) docScanDecision {
	switch lang {
	case DocLangSlashSlash:
		return scanLineCommentDocLine(trimmed, docSlashSlash, stripSlashCommentLine, state)
	case DocLangBlockStar:
		return scanBlockStarDocLine(trimmed, state)
	case DocLangHash:
		return scanLineCommentDocLine(trimmed, docHash, stripHashCommentLine, state)
	case DocLangDashDash:
		return scanLineCommentDocLine(trimmed, docDashDash, stripDashCommentBytes, state)
	case DocLangCSharpXML:
		return scanLineCommentDocLine(trimmed, docTripleSlash, stripCSharpXMLLineBytes, state)
	}
	return docScanDone
}

// scanLineCommentDocLine processes line comment documents
func scanLineCommentDocLine(trimmed, prefix []byte, strip func([]byte) string, state *docScanState) docScanDecision {
	if len(trimmed) == 0 {
		if len(state.collected) == 0 {
			return docScanContinue
		}
		return docScanDone
	}
	if bytes.HasPrefix(trimmed, prefix) {
		state.collected = append(state.collected, strip(trimmed))
		return docScanContinue
	}
	if len(state.collected) == 0 && IsDocWrapperLine(trimmed) {
		return docScanContinue
	}
	return docScanDone
}

// scanBlockStarDocLine handles /** */ block documents and their compatible // prefix lines
func scanBlockStarDocLine(trimmed []byte, state *docScanState) docScanDecision {
	if !state.inBlock && bytes.HasSuffix(trimmed, docBlockEnd) {
		return scanBlockStarEndLine(trimmed, state)
	}
	if state.inBlock {
		return scanBlockStarBodyLine(trimmed, state)
	}
	return scanBlockStarFallbackLine(trimmed, state)
}

// scanBlockStarEndLine handles the block comment end line
func scanBlockStarEndLine(trimmed []byte, state *docScanState) docScanDecision {
	body := bytes.TrimSuffix(trimmed, docBlockEnd)
	body = bytes.TrimSpace(body)
	if bytes.HasPrefix(trimmed, docBlockStart) {
		inner := bytes.TrimPrefix(body, docBlockStart)
		inner = bytes.TrimSpace(inner)
		if len(inner) != 0 {
			state.collected = append(state.collected, string(inner))
		}
		return docScanDone
	}
	state.inBlock = true
	if len(body) != 0 {
		state.collected = append(state.collected, StripBlockStarLineBytes(body))
	}
	return docScanContinue
}

// scanBlockStarBodyLine handles block comment inner lines
func scanBlockStarBodyLine(trimmed []byte, state *docScanState) docScanDecision {
	if bytes.HasPrefix(trimmed, docBlockStart) {
		body := bytes.TrimPrefix(trimmed, docBlockStart)
		body = bytes.TrimSpace(body)
		if len(body) != 0 {
			state.collected = append(state.collected, StripBlockStarLineBytes(body))
		}
		return docScanDone
	}
	state.collected = append(state.collected, StripBlockStarLineBytes(trimmed))
	return docScanContinue
}

// scanBlockStarFallbackLine handles empty lines, // lines, and wrapper lines in block comment mode
func scanBlockStarFallbackLine(trimmed []byte, state *docScanState) docScanDecision {
	if len(trimmed) == 0 {
		if len(state.collected) == 0 {
			return docScanContinue
		}
		return docScanDone
	}
	if bytes.HasPrefix(trimmed, docSlashSlash) {
		state.collected = append(state.collected, stripSlashCommentLine(trimmed))
		return docScanContinue
	}
	if len(state.collected) == 0 && IsDocWrapperLine(trimmed) {
		return docScanContinue
	}
	return docScanDone
}

func stripSlashCommentLine(line []byte) string {
	return stripLineCommentPrefixBytes(line, docSlashSlash)
}

func stripHashCommentLine(line []byte) string {
	return stripLineCommentPrefixBytes(line, docHash)
}

// ExtractPyDocstring extract Python docstring
func ExtractPyDocstring(bodyText string) string {
	s := strings.TrimLeft(bodyText, " \t\r\n")
	if s == "" {
		return ""
	}
	for _, q := range []string{`"""`, `'''`} {
		if strings.HasPrefix(s, q) {
			rest := s[3:]
			end := strings.Index(rest, q)
			if end < 0 {
				return ""
			}
			doc := strings.TrimSpace(rest[:end])
			return firstPyParagraph(doc)
		}
	}
	for _, q := range []string{`"`, `'`} {
		if strings.HasPrefix(s, q) {
			rest := s[1:]
			end := strings.Index(rest, q)
			if end < 0 {
				return ""
			}
			line := strings.TrimSpace(rest[:end])
			if line == "" {
				return ""
			}
			return truncateDoc(line)
		}
	}
	return ""
}

func firstPyParagraph(s string) string {
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		ln := strings.TrimSpace(line)
		if ln == "" {
			if b.Len() > 0 {
				break
			}
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(ln)
		if b.Len() > docMaxLen {
			break
		}
	}
	return truncateDoc(b.String())
}

func stripLineCommentPrefixBytes(line, prefix []byte) string {
	s := bytes.TrimPrefix(line, prefix)
	s = bytes.TrimPrefix(s, []byte("/"))
	s = bytes.TrimPrefix(s, []byte("!"))
	s = bytes.TrimPrefix(s, []byte(" "))
	return string(s)
}

func StripBlockStarLineBytes(line []byte) string {
	s := bytes.TrimSpace(line)
	s = bytes.TrimPrefix(s, []byte("*"))
	s = bytes.TrimPrefix(s, []byte(" "))
	return string(s)
}

func stripDashCommentBytes(line []byte) string {
	s := bytes.TrimPrefix(line, []byte("--"))
	s = bytes.TrimPrefix(s, []byte("-"))
	s = bytes.TrimPrefix(s, []byte(" "))
	return string(s)
}

func stripCSharpXMLLineBytes(line []byte) string {
	s := bytes.TrimPrefix(line, []byte("///"))
	s = bytes.TrimPrefix(s, []byte(" "))
	var b strings.Builder
	b.Grow(len(s))
	depth := 0
	for _, r := range string(s) {
		switch r {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 {
				b.WriteRune(r)
			}
		}
	}
	return strings.TrimSpace(b.String())
}

func firstParagraph(lines []string) string {
	var b strings.Builder
	for i, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			if b.Len() > 0 {
				break
			}
			continue
		}
		if strings.HasPrefix(ln, "@") {
			break
		}
		if i > 0 && b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(ln)
		if b.Len() > docMaxLen {
			break
		}
	}
	return truncateDoc(b.String())
}

func truncateDoc(s string) string {
	if len(s) <= docMaxLen {
		return s
	}
	cut := docMaxLen
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut] + "…"
}

// VisibilityPublic / VisibilityPrivate etc. are the canonical values ​​of Node.Meta[basetypes.MetaVisibility]
// Please use constants defined in the basetypes package: basetypes.VisibilityPublic etc.
const (
	VisibilityPublic    = basetypes.VisibilityPublic
	VisibilityPrivate   = basetypes.VisibilityPrivate
	VisibilityProtected = basetypes.VisibilityProtected
	VisibilityInternal  = basetypes.VisibilityInternal
	VisibilityPackage   = basetypes.VisibilityPackage
)
