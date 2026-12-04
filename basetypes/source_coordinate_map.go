package basetypes

import (
	"errors"
	"sort"
	"unicode/utf8"
)

// SourcePositionEncoding describes the unit used by a protocol character offset.
type SourcePositionEncoding uint8

const (
	// SourcePositionEncodingUTF8 counts UTF-8 bytes from the start of a line.
	SourcePositionEncodingUTF8 SourcePositionEncoding = iota + 1
	// SourcePositionEncodingUTF16 counts UTF-16 code units from the start of a line.
	SourcePositionEncodingUTF16
	// SourcePositionEncodingUTF32 counts Unicode code points from the start of a line.
	SourcePositionEncodingUTF32
)

const (
	invalidSourceCoordinateMessage         = "invalid source coordinate"
	invalidSourcePositionEncodingMessage   = "invalid source position encoding"
	ambiguousSourcePositionEncodingMessage = "ambiguous source position encoding"
)

var (
	// ErrInvalidSourceCoordinate reports an out-of-range or non-boundary source position.
	ErrInvalidSourceCoordinate = errors.New(invalidSourceCoordinateMessage)
	// ErrInvalidSourcePositionEncoding reports an unsupported encoding or invalid UTF-8 source line.
	ErrInvalidSourcePositionEncoding = errors.New(invalidSourcePositionEncodingMessage)
	// ErrAmbiguousSourcePositionEncoding reports a position that cannot be safely interpreted without its encoding.
	ErrAmbiguousSourcePositionEncoding = errors.New(ambiguousSourcePositionEncodingMessage)
)

// SourceCoordinateMap maps positions within one immutable source snapshot.
// The caller retains ownership of source and must not mutate it while the map is used.
// Protocol offsets must be converted against this same snapshot; rune counts or display columns are not interchangeable.
type SourceCoordinateMap struct {
	source     []byte
	lineStarts []int
	// validUTF8 is computed with the line index so each position lookup stays O(log lines).
	// Invalid byte streams keep their historical byte-addressable positions for raw search results.
	validUTF8  bool
}

// NewSourceCoordinateMap builds a line-start index without copying the source snapshot.
func NewSourceCoordinateMap(source []byte) *SourceCoordinateMap {
	lineStarts, validUTF8 := sourceLineStarts(source)
	return &SourceCoordinateMap{source: source, lineStarts: lineStarts, validUTF8: validUTF8}
}

func sourceLineStarts(source []byte) ([]int, bool) {
	starts := []int{0}
	validUTF8 := true
	for offset := 0; offset < len(source); {
		if source[offset] == '\n' {
			starts = append(starts, offset+1)
		}
		_, width := utf8.DecodeRune(source[offset:])
		if width == 1 && source[offset] >= utf8.RuneSelf {
			validUTF8 = false
		}
		offset += width
	}
	return starts, validUTF8
}

// PublicPositionAtByteOffset converts a zero-based byte offset to a one-based line and UTF-8 byte column.
func (m *SourceCoordinateMap) PublicPositionAtByteOffset(offset int) (LexicalPosition, error) {
	if m == nil || offset < 0 || offset > len(m.source) || len(m.lineStarts) == 0 || !m.isUTF8Boundary(offset) {
		return LexicalPosition{}, ErrInvalidSourceCoordinate
	}
	lineIndex := sort.Search(len(m.lineStarts), func(index int) bool { return m.lineStarts[index] > offset }) - 1
	if lineIndex < 0 {
		return LexicalPosition{}, ErrInvalidSourceCoordinate
	}
	return LexicalPosition{Line: lineIndex + SourceLineBase, Column: offset - m.lineStarts[lineIndex] + SourceColumnBase}, nil
}

// ByteOffsetFromPublicPosition converts a one-based line and UTF-8 byte column to a zero-based byte offset.
func (m *SourceCoordinateMap) ByteOffsetFromPublicPosition(position LexicalPosition) (int, error) {
	start, end, _, err := m.lineBounds(position.Line)
	if err != nil || position.Column < SourceColumnBase {
		return 0, ErrInvalidSourceCoordinate
	}
	columnOffset := position.Column - SourceColumnBase
	if columnOffset > end-start {
		return 0, ErrInvalidSourceCoordinate
	}
	offset := start + columnOffset
	if !m.isUTF8Boundary(offset) {
		return 0, ErrInvalidSourceCoordinate
	}
	return offset, nil
}

// PublicPositionFromEncodedPosition converts a zero-based protocol line and character to a public position.
func (m *SourceCoordinateMap) PublicPositionFromEncodedPosition(line, character int, encoding SourcePositionEncoding) (LexicalPosition, error) {
	publicLine := SourceLineFromZeroBased(line)
	if publicLine == UnknownSourceLine || character < 0 {
		return LexicalPosition{}, ErrInvalidSourceCoordinate
	}
	start, _, protocolEnd, err := m.lineBounds(publicLine)
	if err != nil {
		return LexicalPosition{}, err
	}
	lineText := m.source[start:protocolEnd]
	if !utf8.Valid(lineText) {
		return LexicalPosition{}, ErrInvalidSourcePositionEncoding
	}
	byteOffset, err := byteOffsetFromEncodedCharacter(lineText, character, encoding)
	if err != nil {
		return LexicalPosition{}, err
	}
	return LexicalPosition{Line: publicLine, Column: byteOffset + SourceColumnBase}, nil
}

// PublicPositionFromUnspecifiedEncoding accepts only positions with one unambiguous byte boundary.
func (m *SourceCoordinateMap) PublicPositionFromUnspecifiedEncoding(line, character int) (LexicalPosition, error) {
	encodings := [...]SourcePositionEncoding{
		SourcePositionEncodingUTF8,
		SourcePositionEncodingUTF16,
		SourcePositionEncodingUTF32,
	}
	var candidate LexicalPosition
	hasCandidate := false
	var invalidSourceEncoding error
	for _, encoding := range encodings {
		position, err := m.PublicPositionFromEncodedPosition(line, character, encoding)
		if err != nil {
			if errors.Is(err, ErrInvalidSourcePositionEncoding) {
				invalidSourceEncoding = err
			}
			continue
		}
		if hasCandidate && position != candidate {
			return LexicalPosition{}, ErrAmbiguousSourcePositionEncoding
		}
		candidate, hasCandidate = position, true
	}
	if !hasCandidate {
		// Reserve ambiguity for multiple successful interpretations; exhausted valid inputs are malformed coordinates.
		if invalidSourceEncoding != nil {
			return LexicalPosition{}, invalidSourceEncoding
		}
		return LexicalPosition{}, ErrInvalidSourceCoordinate
	}
	return candidate, nil
}

// PublicRangeFromUnspecifiedEncoding accepts a range only when every valid encoding maps both endpoints identically.
func (m *SourceCoordinateMap) PublicRangeFromUnspecifiedEncoding(startLine, startCharacter, endLine, endCharacter int) (LexicalPosition, LexicalPosition, error) {
	encodings := [...]SourcePositionEncoding{
		SourcePositionEncodingUTF8,
		SourcePositionEncodingUTF16,
		SourcePositionEncodingUTF32,
	}
	var candidateStart, candidateEnd LexicalPosition
	hasCandidate := false
	var invalidSourceEncoding error
	for _, encoding := range encodings {
		start, startErr := m.PublicPositionFromEncodedPosition(startLine, startCharacter, encoding)
		end, endErr := m.PublicPositionFromEncodedPosition(endLine, endCharacter, encoding)
		if startErr != nil || endErr != nil {
			if errors.Is(startErr, ErrInvalidSourcePositionEncoding) || errors.Is(endErr, ErrInvalidSourcePositionEncoding) {
				invalidSourceEncoding = ErrInvalidSourcePositionEncoding
			}
			continue
		}
		if hasCandidate && (start != candidateStart || end != candidateEnd) {
			return LexicalPosition{}, LexicalPosition{}, ErrAmbiguousSourcePositionEncoding
		}
		candidateStart, candidateEnd, hasCandidate = start, end, true
	}
	if !hasCandidate {
		// As above, malformed ranges must not be mislabeled as encoding ambiguity.
		if invalidSourceEncoding != nil {
			return LexicalPosition{}, LexicalPosition{}, invalidSourceEncoding
		}
		return LexicalPosition{}, LexicalPosition{}, ErrInvalidSourceCoordinate
	}
	return candidateStart, candidateEnd, nil
}

// EncodedCharacterFromPublicPosition converts a public byte column to a zero-based protocol character.
func (m *SourceCoordinateMap) EncodedCharacterFromPublicPosition(line, column int, encoding SourcePositionEncoding) (int, error) {
	start, _, protocolEnd, err := m.lineBounds(line)
	if err != nil || column < SourceColumnBase {
		return 0, ErrInvalidSourceCoordinate
	}
	columnOffset := column - SourceColumnBase
	if columnOffset > protocolEnd-start {
		return 0, ErrInvalidSourceCoordinate
	}
	byteOffset := start + columnOffset
	lineText := m.source[start:protocolEnd]
	if !utf8.Valid(lineText) {
		return 0, ErrInvalidSourcePositionEncoding
	}
	prefix := lineText[:byteOffset-start]
	if !utf8.Valid(prefix) {
		return 0, ErrInvalidSourceCoordinate
	}
	return encodedCharacterLength(prefix, encoding)
}

func (m *SourceCoordinateMap) lineBounds(line int) (int, int, int, error) {
	if m == nil || line < SourceLineBase || line > len(m.lineStarts) || len(m.lineStarts) == 0 {
		return 0, 0, 0, ErrInvalidSourceCoordinate
	}
	index := line - SourceLineBase
	start := m.lineStarts[index]
	end := len(m.source)
	if index+1 < len(m.lineStarts) {
		end = m.lineStarts[index+1] - 1
	}
	protocolEnd := end
	if index+1 < len(m.lineStarts) && protocolEnd > start && m.source[protocolEnd-1] == '\r' {
		protocolEnd--
	}
	return start, end, protocolEnd, nil
}

func (m *SourceCoordinateMap) isUTF8Boundary(offset int) bool {
	if !m.validUTF8 || offset == 0 || offset == len(m.source) {
		return true
	}
	return utf8.RuneStart(m.source[offset])
}

func byteOffsetFromEncodedCharacter(line []byte, character int, encoding SourcePositionEncoding) (int, error) {
	if character < 0 || encoding < SourcePositionEncodingUTF8 || encoding > SourcePositionEncodingUTF32 {
		return 0, ErrInvalidSourcePositionEncoding
	}
	byteOffset, encodedOffset := 0, 0
	for byteOffset < len(line) {
		if encodedOffset == character {
			return byteOffset, nil
		}
		r, width := utf8.DecodeRune(line[byteOffset:])
		units := encodedRuneWidth(r, width, encoding)
		if character < encodedOffset+units {
			return 0, ErrInvalidSourceCoordinate
		}
		byteOffset += width
		encodedOffset += units
	}
	if encodedOffset == character {
		return byteOffset, nil
	}
	return 0, ErrInvalidSourceCoordinate
}

func encodedCharacterLength(source []byte, encoding SourcePositionEncoding) (int, error) {
	if encoding < SourcePositionEncodingUTF8 || encoding > SourcePositionEncodingUTF32 {
		return 0, ErrInvalidSourcePositionEncoding
	}
	encodedOffset := 0
	for byteOffset := 0; byteOffset < len(source); {
		r, width := utf8.DecodeRune(source[byteOffset:])
		encodedOffset += encodedRuneWidth(r, width, encoding)
		byteOffset += width
	}
	return encodedOffset, nil
}

func encodedRuneWidth(r rune, utf8Width int, encoding SourcePositionEncoding) int {
	switch encoding {
	case SourcePositionEncodingUTF8:
		return utf8Width
	case SourcePositionEncodingUTF16:
		if r > 0xFFFF {
			return 2
		}
		return 1
	default:
		return 1
	}
}
