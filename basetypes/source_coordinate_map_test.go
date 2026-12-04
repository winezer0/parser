package basetypes

import (
	"errors"
	"testing"
)

func TestSourceCoordinateMapPublicBytePositions(t *testing.T) {
	tests := []struct {
		name   string
		source string
		offset int
		want   LexicalPosition
	}{
		{name: "empty source start", source: "", offset: 0, want: LexicalPosition{Line: 1, Column: 1}},
		{name: "first byte", source: "\ta\nb\n", offset: 0, want: LexicalPosition{Line: 1, Column: 1}},
		{name: "tab is one byte", source: "\ta\nb\n", offset: 1, want: LexicalPosition{Line: 1, Column: 2}},
		{name: "line end", source: "\ta\nb\n", offset: 2, want: LexicalPosition{Line: 1, Column: 3}},
		{name: "next line start", source: "\ta\nb\n", offset: 3, want: LexicalPosition{Line: 2, Column: 1}},
		{name: "trailing empty line", source: "\ta\nb\n", offset: 5, want: LexicalPosition{Line: 3, Column: 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			coordinates := NewSourceCoordinateMap([]byte(test.source))
			got, err := coordinates.PublicPositionAtByteOffset(test.offset)
			if err != nil {
				t.Fatalf("PublicPositionAtByteOffset() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("PublicPositionAtByteOffset() = %#v, want %#v", got, test.want)
			}
			gotOffset, err := coordinates.ByteOffsetFromPublicPosition(got)
			if err != nil || gotOffset != test.offset {
				t.Fatalf("ByteOffsetFromPublicPosition() = %d, %v, want %d", gotOffset, err, test.offset)
			}
		})
	}

	coordinates := NewSourceCoordinateMap([]byte("a\n"))
	for _, offset := range []int{-1, 3} {
		if _, err := coordinates.PublicPositionAtByteOffset(offset); !errors.Is(err, ErrInvalidSourceCoordinate) {
			t.Errorf("PublicPositionAtByteOffset(%d) error = %v, want ErrInvalidSourceCoordinate", offset, err)
		}
	}
	for _, position := range []LexicalPosition{{Line: 0, Column: 1}, {Line: 2, Column: 2}, {Line: 1, Column: 0}} {
		if _, err := coordinates.ByteOffsetFromPublicPosition(position); !errors.Is(err, ErrInvalidSourceCoordinate) {
			t.Errorf("ByteOffsetFromPublicPosition(%#v) error = %v, want ErrInvalidSourceCoordinate", position, err)
		}
	}
	var nilCoordinates *SourceCoordinateMap
	if _, err := nilCoordinates.PublicPositionAtByteOffset(0); !errors.Is(err, ErrInvalidSourceCoordinate) {
		t.Fatalf("nil map error = %v, want ErrInvalidSourceCoordinate", err)
	}
}

func TestSourceCoordinateMapProtocolEncodingRoundTrip(t *testing.T) {
	source := []byte("a你好 🚀e\u0301\r\nz")
	coordinates := NewSourceCoordinateMap(source)
	tests := []struct {
		name      string
		encoding  SourcePositionEncoding
		character int
	}{
		{name: "UTF-8 counts bytes", encoding: SourcePositionEncodingUTF8, character: 12},
		{name: "UTF-16 counts surrogate pair", encoding: SourcePositionEncodingUTF16, character: 6},
		{name: "UTF-32 counts code points", encoding: SourcePositionEncodingUTF32, character: 5},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			position, err := coordinates.PublicPositionFromEncodedPosition(0, test.character, test.encoding)
			if err != nil {
				t.Fatalf("PublicPositionFromEncodedPosition() error = %v", err)
			}
			if want := (LexicalPosition{Line: 1, Column: 13}); position != want {
				t.Fatalf("PublicPositionFromEncodedPosition() = %#v, want %#v", position, want)
			}
			got, err := coordinates.EncodedCharacterFromPublicPosition(position.Line, position.Column, test.encoding)
			if err != nil || got != test.character {
				t.Fatalf("EncodedCharacterFromPublicPosition() = %d, %v, want %d", got, err, test.character)
			}
		})
	}

	lineEnd, err := coordinates.PublicPositionFromEncodedPosition(0, 8, SourcePositionEncodingUTF16)
	if err != nil || lineEnd != (LexicalPosition{Line: 1, Column: 16}) {
		t.Fatalf("CRLF line end = %#v, %v, want line 1 byte column 16", lineEnd, err)
	}
	nextLine, err := coordinates.PublicPositionAtByteOffset(17)
	if err != nil || nextLine != (LexicalPosition{Line: 2, Column: 1}) {
		t.Fatalf("position after CRLF = %#v, %v, want line 2 column 1", nextLine, err)
	}
	if _, err := coordinates.EncodedCharacterFromPublicPosition(1, 17, SourcePositionEncodingUTF16); !errors.Is(err, ErrInvalidSourceCoordinate) {
		t.Fatalf("position inside CRLF error = %v, want ErrInvalidSourceCoordinate", err)
	}
}

func TestSourceCoordinateMapRejectsInvalidBoundariesAndEncodings(t *testing.T) {
	coordinates := NewSourceCoordinateMap([]byte("🚀"))
	for _, test := range []struct {
		name      string
		character int
		encoding  SourcePositionEncoding
	}{
		{name: "inside UTF-8 rune", character: 1, encoding: SourcePositionEncodingUTF8},
		{name: "inside UTF-16 surrogate pair", character: 1, encoding: SourcePositionEncodingUTF16},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := coordinates.PublicPositionFromEncodedPosition(0, test.character, test.encoding); !errors.Is(err, ErrInvalidSourceCoordinate) {
				t.Fatalf("conversion error = %v, want ErrInvalidSourceCoordinate", err)
			}
		})
	}
	if _, err := coordinates.PublicPositionFromEncodedPosition(0, 1, SourcePositionEncoding(9)); !errors.Is(err, ErrInvalidSourcePositionEncoding) {
		t.Fatalf("unsupported encoding error = %v, want ErrInvalidSourcePositionEncoding", err)
	}
	if _, err := NewSourceCoordinateMap([]byte{0xff}).PublicPositionFromEncodedPosition(0, 0, SourcePositionEncodingUTF16); !errors.Is(err, ErrInvalidSourcePositionEncoding) {
		t.Fatalf("invalid UTF-8 error = %v, want ErrInvalidSourcePositionEncoding", err)
	}
	if _, err := coordinates.EncodedCharacterFromPublicPosition(1, 2, SourcePositionEncodingUTF16); !errors.Is(err, ErrInvalidSourceCoordinate) {
		t.Fatalf("public column inside UTF-8 rune error = %v, want ErrInvalidSourceCoordinate", err)
	}
	if _, err := coordinates.EncodedCharacterFromPublicPosition(1, 5, SourcePositionEncoding(9)); !errors.Is(err, ErrInvalidSourcePositionEncoding) {
		t.Fatalf("unsupported reverse encoding error = %v, want ErrInvalidSourcePositionEncoding", err)
	}
}

func TestSourceCoordinateMapRejectsPublicPositionsInsideUTF8Runes(t *testing.T) {
	coordinates := NewSourceCoordinateMap([]byte("a🚀b"))
	for _, offset := range []int{2, 3, 4} {
		if _, err := coordinates.PublicPositionAtByteOffset(offset); !errors.Is(err, ErrInvalidSourceCoordinate) {
			t.Errorf("PublicPositionAtByteOffset(%d) error = %v, want ErrInvalidSourceCoordinate", offset, err)
		}
		if _, err := coordinates.ByteOffsetFromPublicPosition(LexicalPosition{Line: 1, Column: offset + 1}); !errors.Is(err, ErrInvalidSourceCoordinate) {
			t.Errorf("ByteOffsetFromPublicPosition(%d) error = %v, want ErrInvalidSourceCoordinate", offset+1, err)
		}
	}

	// Raw byte sources remain addressable when the input itself is not UTF-8 text.
	invalidUTF8 := NewSourceCoordinateMap([]byte{0xff, 'x'})
	position, err := invalidUTF8.PublicPositionAtByteOffset(1)
	if err != nil || position != (LexicalPosition{Line: 1, Column: 2}) {
		t.Fatalf("raw invalid-UTF-8 byte position = %#v, %v", position, err)
	}
	if offset, err := invalidUTF8.ByteOffsetFromPublicPosition(position); err != nil || offset != 1 {
		t.Fatalf("raw invalid-UTF-8 byte offset = %d, %v", offset, err)
	}
}

func TestSourceCoordinateMapAcceptsOnlyProvableUnspecifiedEncoding(t *testing.T) {
	for _, test := range []struct {
		name      string
		source    string
		character int
		want      LexicalPosition
		wantError error
	}{
		{name: "ASCII position", source: "abc", character: 2, want: LexicalPosition{Line: 1, Column: 3}},
		{name: "CJK boundary shared by UTF-16 and UTF-32", source: "你a", character: 1, want: LexicalPosition{Line: 1, Column: 4}},
		{name: "emoji interpretations disagree", source: "🚀 Woo", character: 3, wantError: ErrAmbiguousSourcePositionEncoding},
		{name: "out of range under every encoding", source: "abc", character: 9, wantError: ErrInvalidSourceCoordinate},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := NewSourceCoordinateMap([]byte(test.source)).PublicPositionFromUnspecifiedEncoding(0, test.character)
			if test.wantError != nil {
				if !errors.Is(err, test.wantError) {
					t.Fatalf("conversion error = %v, want %v", err, test.wantError)
				}
				return
			}
			if err != nil || got != test.want {
				t.Fatalf("conversion = %#v, %v, want %#v", got, err, test.want)
			}
		})
	}
	if _, err := NewSourceCoordinateMap([]byte{0xff}).PublicPositionFromUnspecifiedEncoding(0, 0); !errors.Is(err, ErrInvalidSourcePositionEncoding) {
		t.Fatalf("invalid UTF-8 source error = %v, want ErrInvalidSourcePositionEncoding", err)
	}
}

func TestSourceCoordinateMapUnspecifiedRangeUsesOneEncodingForBothEndpoints(t *testing.T) {
	coordinates := NewSourceCoordinateMap([]byte("🚀x"))
	if _, _, err := coordinates.PublicRangeFromUnspecifiedEncoding(0, 2, 0, 5); !errors.Is(err, ErrInvalidSourceCoordinate) {
		t.Fatalf("range with no coherent encoding error = %v, want invalid coordinate", err)
	}
	start, end, err := NewSourceCoordinateMap([]byte("你 a")).PublicRangeFromUnspecifiedEncoding(0, 1, 0, 2)
	if err != nil || start != (LexicalPosition{Line: 1, Column: 4}) || end != (LexicalPosition{Line: 1, Column: 5}) {
		t.Fatalf("unambiguous range = %#v-%#v, %v", start, end, err)
	}
	if _, _, err := NewSourceCoordinateMap([]byte("abc")).PublicRangeFromUnspecifiedEncoding(0, 9, 0, 10); !errors.Is(err, ErrInvalidSourceCoordinate) {
		t.Fatalf("out-of-range range error = %v, want invalid coordinate", err)
	}
	if _, _, err := NewSourceCoordinateMap([]byte("🚀 Woo")).PublicRangeFromUnspecifiedEncoding(0, 3, 0, 4); !errors.Is(err, ErrAmbiguousSourcePositionEncoding) {
		t.Fatalf("range with differing valid encodings error = %v, want ambiguity", err)
	}
}
