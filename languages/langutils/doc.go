package langutils

import (
	"bytes"
	"strings"

	"github.com/winezer0/parser/basetypes"
)

// docMaxLen caps the stored doc comment length. 400 chars covers a
// typical first paragraph (~80 tokens) without bloating GCX1 responses.
const docMaxLen = 400

// DocCommentLang 控制辅助函数应用的前缀剥离规则
type DocCommentLang int

const (
	// DocLangSlashSlash 剥离前导 "//"（和可选空格）
	// 适用于 Go, JavaScript, TypeScript, Rust (///, //!), C/C++,
	// C#, Swift, Dart, Kotlin, Scala 行注释
	DocLangSlashSlash DocCommentLang = iota
	// DocLangBlockStar 处理 JSDoc/Javadoc/PHPDoc 风格的 /** ... */ 块
	DocLangBlockStar
	// DocLangHash 剥离前导 "#"（和可选空格）
	// 适用于 Python, Ruby, Bash, R, Makefile
	DocLangHash
	// DocLangCSharpXML 剥离 C# XML 文档标记
	DocLangCSharpXML
	// DocLangDashDash 剥离前导 "--"
	// 适用于 Lua, SQL, Haskell, Ada
	DocLangDashDash
)

// docWrapperKeywords 是文档注释和实际声明之间的"包装器"行的前导标记
var docWrapperKeywords = []string{
	"export", "export default", "default",
	"public", "private", "protected", "internal", "pub",
	"module.exports", "abstract", "final",
}

// IsDocWrapperLine 判断非注释行是否为声明包装器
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

// ExtractDocAbove 从 startRow0 向上遍历收集连续的注释行，
// 并将第一段作为单行返回，截断到 docMaxLen
func ExtractDocAbove(src []byte, startRow0 int, lang DocCommentLang) string {
	if startRow0 <= 0 || len(src) == 0 {
		return ""
	}
	end := -1
	{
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
	}
	if end < 0 {
		return ""
	}

	var (
		slashSlash  = []byte("//")
		hash        = []byte("#")
		tripleSlash = []byte("///")
		blockEnd    = []byte("*/")
		blockStart  = []byte("/**")
		dashDash    = []byte("--")
	)

	collected := make([]string, 0, 8)
	inBlock := false
	for end >= 0 {
		prev := bytes.LastIndexByte(src[:end], '\n')
		line := bytes.TrimRight(src[prev+1:end], "\r")
		trimmed := bytes.TrimSpace(line)
		end = prev

		switch lang {
		case DocLangSlashSlash:
			if len(trimmed) == 0 {
				if len(collected) == 0 {
					continue
				}
				goto done
			}
			if bytes.HasPrefix(trimmed, slashSlash) {
				collected = append(collected, stripLineCommentPrefixBytes(trimmed, slashSlash))
				continue
			}
			if len(collected) == 0 && IsDocWrapperLine(trimmed) {
				continue
			}
			goto done

		case DocLangBlockStar:
			if !inBlock && bytes.HasSuffix(trimmed, blockEnd) {
				body := bytes.TrimSuffix(trimmed, blockEnd)
				body = bytes.TrimSpace(body)
				if bytes.HasPrefix(trimmed, blockStart) {
					inner := bytes.TrimPrefix(body, blockStart)
					inner = bytes.TrimSpace(inner)
					if len(inner) != 0 {
						collected = append(collected, string(inner))
					}
					goto done
				}
				inBlock = true
				if len(body) != 0 {
					collected = append(collected, StripBlockStarLineBytes(body))
				}
				continue
			}
			if inBlock {
				if bytes.HasPrefix(trimmed, blockStart) {
					body := bytes.TrimPrefix(trimmed, blockStart)
					body = bytes.TrimSpace(body)
					if len(body) != 0 {
						collected = append(collected, StripBlockStarLineBytes(body))
					}
					goto done
				}
				collected = append(collected, StripBlockStarLineBytes(trimmed))
				continue
			}
			if len(trimmed) == 0 {
				if len(collected) == 0 {
					continue
				}
				goto done
			}
			if bytes.HasPrefix(trimmed, slashSlash) {
				collected = append(collected, stripLineCommentPrefixBytes(trimmed, slashSlash))
				continue
			}
			if len(collected) == 0 && IsDocWrapperLine(trimmed) {
				continue
			}
			goto done

		case DocLangHash:
			if len(trimmed) == 0 {
				if len(collected) == 0 {
					continue
				}
				goto done
			}
			if bytes.HasPrefix(trimmed, hash) {
				collected = append(collected, stripLineCommentPrefixBytes(trimmed, hash))
				continue
			}
			if len(collected) == 0 && IsDocWrapperLine(trimmed) {
				continue
			}
			goto done

		case DocLangDashDash:
			if len(trimmed) == 0 {
				if len(collected) == 0 {
					continue
				}
				goto done
			}
			if bytes.HasPrefix(trimmed, dashDash) {
				collected = append(collected, stripDashCommentBytes(trimmed))
				continue
			}
			if len(collected) == 0 && IsDocWrapperLine(trimmed) {
				continue
			}
			goto done

		case DocLangCSharpXML:
			if len(trimmed) == 0 {
				if len(collected) == 0 {
					continue
				}
				goto done
			}
			if bytes.HasPrefix(trimmed, tripleSlash) {
				collected = append(collected, stripCSharpXMLLineBytes(trimmed))
				continue
			}
			if len(collected) == 0 && IsDocWrapperLine(trimmed) {
				continue
			}
			goto done
		}
	}

done:
	if len(collected) == 0 {
		return ""
	}
	for i, j := 0, len(collected)-1; i < j; i, j = i+1, j-1 {
		collected[i], collected[j] = collected[j], collected[i]
	}
	return firstParagraph(collected)
}

// ExtractPyDocstring 提取 Python docstring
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

// VisibilityPublic / VisibilityPrivate 等是 Node.Meta[basetypes.MetaVisibility] 的规范值
// 请使用 basetypes 包中定义的常量：basetypes.VisibilityPublic 等
const (
	VisibilityPublic    = basetypes.VisibilityPublic
	VisibilityPrivate   = basetypes.VisibilityPrivate
	VisibilityProtected = basetypes.VisibilityProtected
	VisibilityInternal  = basetypes.VisibilityInternal
	VisibilityPackage   = basetypes.VisibilityPackage
)
