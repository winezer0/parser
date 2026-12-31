package basetypes

import (
	"encoding/binary"
	"errors"
	"hash"
	"strconv"
	"strings"

	"github.com/winezer0/parser/contenthash"
)

const (
	// NativeIdentityVersion identifies the input framing and short ID encoding contract.
	NativeIdentityVersion    = "graph-identity/v1"
	resolvedIdentityDomain   = "resolved-node"
	unresolvedIdentityDomain = "unresolved-target"
	base36Digits             = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	nativeIDMaxLength        = 13
)

// ErrInvalidNativeID identifies a noncanonical or out-of-range graph ID.
var ErrInvalidNativeID = errors.New("graph identity: invalid native ID")

// NativeIdentityID hashes length-prefixed fields in a versioned identity domain.
// Each list retains its own size and boundaries. The first eight digest bytes
// form an unsigned big-endian integer.
func NativeIdentityID(domain string, groups ...[]string) string {
	digest := contenthash.New()
	encoding := identityEncoding{digest: digest}
	encoding.field(NativeIdentityVersion)
	encoding.field(domain)
	encoding.count(len(groups))
	for _, group := range groups {
		encoding.count(len(group))
		for _, value := range group {
			encoding.field(value)
		}
	}
	var buffer [contenthash.Size]byte
	sum := digest.Sum(buffer[:0])
	return encodeNativeID(binary.BigEndian.Uint64(sum))
}

type identityEncoding struct {
	digest  hash.Hash
	scratch [binary.MaxVarintLen64]byte
	value   []byte
}

// count encodes a nonnegative length with canonical unsigned varint encoding.
func (w *identityEncoding) count(n int) {
	length := binary.PutUvarint(w.scratch[:], uint64(n))
	_, _ = w.digest.Write(w.scratch[:length])
}

// field writes a byte length followed by the original string bytes.
func (w *identityEncoding) field(s string) {
	w.count(len(s))
	w.value = append(w.value[:0], s...)
	_, _ = w.digest.Write(w.value)
}

// encodeNativeID writes the canonical uppercase, unpadded base-36 representation.
func encodeNativeID(value uint64) string {
	var result [nativeIDMaxLength]byte
	i := len(result) - 1
	for value >= 36 {
		result[i] = base36Digits[value%36]
		value /= 36
		i--
	}
	result[i] = base36Digits[value]
	return string(result[i:])
}

// ParseNativeID validates the canonical uppercase, unpadded encoding.
func ParseNativeID(id string) (uint64, error) {
	if len(id) == 0 || len(id) > nativeIDMaxLength || strings.IndexByte(id, '+') >= 0 {
		return 0, ErrInvalidNativeID
	}
	value, err := strconv.ParseUint(id, 36, 64)
	if err != nil || encodeNativeID(value) != id {
		return 0, ErrInvalidNativeID
	}
	return value, nil
}

// NativeNodeID derives a compact identity directly from structured target fields.
func (t ToNode) NativeNodeID() string {
	var fields canonicalIDFields
	t.canonicalFields(&fields)
	var values [canonicalIDFieldCapacity * 2]string
	for i, field := range fields.values[:fields.count] {
		values[i*2], values[i*2+1] = field.key, field.value
	}
	domain := unresolvedIdentityDomain
	if t.IsResolved {
		domain = resolvedIdentityDomain
	}
	return NativeIdentityID(domain, values[:fields.count*2])
}

// SameNodeIdentity compares normalized target fields before short-ID deduplication.
func (t ToNode) SameNodeIdentity(other ToNode) bool {
	var left, right canonicalIDFields
	t.canonicalFields(&left)
	other.canonicalFields(&right)
	return left == right
}
