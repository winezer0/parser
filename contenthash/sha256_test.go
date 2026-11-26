package contenthash

import (
	"encoding/hex"
	"errors"
	"fmt"
	"testing"
)

const abcDigest = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

// TestSHA256Vectors checks complete binary, hexadecimal and streaming results.
func TestSHA256Vectors(t *testing.T) {
	for _, test := range []struct{ input, want string }{
		{"", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"abc", abcDigest},
	} {
		t.Run(test.input, func(t *testing.T) {
			if got := FullHex([]byte(test.input)); got != test.want {
				t.Fatalf("full hex: %q", got)
			}
			sum := Sum256([]byte(test.input))
			if got := hex.EncodeToString(sum[:]); got != test.want {
				t.Fatal(got)
			}
			got, err := Hex([]byte(test.input))
			if err != nil || got != test.want {
				t.Fatalf("hex: %q %v", got, err)
			}
			hash := New()
			for _, part := range []byte(test.input) {
				if _, err := hash.Write([]byte{part}); err != nil {
					t.Fatal(err)
				}
			}
			if got := hex.EncodeToString(hash.Sum(nil)); got != test.want {
				t.Fatal(got)
			}
		})
	}
}

// TestHexLengths verifies every supported character length, including odd lengths.
func TestHexLengths(t *testing.T) {
	for length := 1; length <= HexSize; length++ {
		t.Run(fmt.Sprint(length), func(t *testing.T) {
			got, err := Hex([]byte("abc"), length)
			if err != nil || got != abcDigest[:length] {
				t.Fatalf("hex: %q %v", got, err)
			}
			got, err = ID("submission-", []byte("abc"), length)
			if err != nil || got != "submission-"+abcDigest[:length] {
				t.Fatalf("id: %q %v", got, err)
			}
		})
	}
}

// TestInvalidLengths rejects explicit zero, out-of-range values and multiple options.
func TestInvalidLengths(t *testing.T) {
	for _, lengths := range [][]int{{0}, {-1}, {65}, {16, 32}} {
		t.Run(fmt.Sprint(lengths), func(t *testing.T) {
			got, err := Hex(nil, lengths...)
			if got != "" || !errors.Is(err, ErrInvalidLength) {
				t.Fatalf("hex: %q %v", got, err)
			}
			got, err = ID("prefix-", nil, lengths...)
			if got != "" || !errors.Is(err, ErrInvalidLength) {
				t.Fatalf("id: %q %v", got, err)
			}
		})
	}
}

// TestPrefixPreservation never inserts separators, trims text or counts prefix bytes as digest length.
func TestPrefixPreservation(t *testing.T) {
	for _, prefix := range []string{"", "submission-", "prefix:", " raw prefix / "} {
		if got := FullID(prefix, []byte("abc")); got != prefix+abcDigest {
			t.Fatalf("full id: %q", got)
		}
		got, err := ID(prefix, []byte("abc"))
		if err != nil || got != prefix+abcDigest {
			t.Fatalf("id: %q %v", got, err)
		}
	}
	left, right := New(), New()
	if _, err := left.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(right.Sum(nil)) != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Fatal("stream instances share state")
	}
}
