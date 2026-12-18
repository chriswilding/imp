package bytediff

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiff(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want []Hunk
	}{
		{"Equal", "abcdef", "abcdef", nil},
		{"BothEmpty", "", "", nil},
		{"Changed", "aaaaXaaaa", "aaaaYaaaa", []Hunk{{4, 5, 4, 5}}},
		{"Inserted", "aaaabbbb", "aaaaXYbbbb", []Hunk{{4, 4, 4, 6}}},
		{"Removed", "aaaaXYbbbb", "aaaabbbb", []Hunk{{4, 6, 4, 4}}},
		{"FromEmpty", "", "abc", []Hunk{{0, 0, 0, 3}}},
		{"ToEmpty", "abc", "", []Hunk{{0, 3, 0, 0}}},
		{"ShiftedChange", "0123456789abcdefXghij", "zz0123456789abcdefYghij", []Hunk{{0, 0, 0, 2}, {16, 17, 18, 19}}},
		{"CloseChangesJoin", "aaaaXbbYcccc", "aaaa1bb2cccc", []Hunk{{4, 8, 4, 8}}},
		{"FarChangesApart", "aaaaXbbbbYcccc", "aaaa1bbbb2cccc", []Hunk{{4, 5, 4, 5}, {9, 10, 9, 10}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Diff([]byte(tt.a), []byte(tt.b), 100)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDiffTooDifferent(t *testing.T) {
	_, err := Diff([]byte("abcdefgh"), []byte("ABCDEFGHI"), 16)
	require.ErrorIs(t, err, ErrTooDifferent)
	_, err = Diff([]byte("abcdefgh"), []byte("ABCDEFGHI"), 17)
	require.NoError(t, err)
}

// TestDiffRebuilds checks on random edits of random data that the hunks
// turn a into b, and are in order with at least minMatch equal bytes
// between them.
func TestDiffRebuilds(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for i := range 200 {
		a := make([]byte, r.IntN(300))
		for j := range a {
			a[j] = byte(r.IntN(4))
		}
		b := bytes.Clone(a)
		for range r.IntN(10) {
			p := r.IntN(len(b) + 1)
			switch r.IntN(3) {
			case 0:
				b = append(b[:p:p], append([]byte{byte(r.IntN(4))}, b[p:]...)...)
			case 1:
				if p < len(b) {
					b = append(b[:p:p], b[p+1:]...)
				}
			default:
				if p < len(b) {
					b[p] = byte(r.IntN(4))
				}
			}
		}

		hunks, err := Diff(a, b, 1000)
		require.NoError(t, err, "case %d", i)
		var rebuilt []byte
		at := 0
		for j, h := range hunks {
			if j > 0 {
				assert.GreaterOrEqual(t, h.AStart-hunks[j-1].AEnd, minMatch, "case %d: gap before hunk %d", i, j)
			}
			assert.Equal(t, h.AStart-at, h.BStart-len(rebuilt), "case %d: hunk %d starts at the same place in a and b", i, j)
			rebuilt = append(rebuilt, a[at:h.AStart]...)
			rebuilt = append(rebuilt, b[h.BStart:h.BEnd]...)
			at = h.AEnd
		}
		rebuilt = append(rebuilt, a[at:]...)
		assert.Equal(t, b, rebuilt, "case %d", i)
	}
}

func TestDiffSameLength(t *testing.T) {
	// Removing the 1 and inserting a 0 after the zeros also takes two
	// edits, but a changed byte is likelier.
	a := []byte{0x70, 0xc6, 0, 0, 0, 0, 0, 0, 7, 7, 7, 7}
	b := []byte{0x01, 0x00, 0, 0, 0, 0, 0, 0, 7, 7, 7, 7}
	got, err := Diff(a, b, 100)
	require.NoError(t, err)
	assert.Equal(t, []Hunk{{0, 2, 0, 2}}, got)

	// A shift is still found when it takes fewer edits.
	a = []byte("0123456789abcdefghij")
	b = []byte("123456789abcdefghijX")
	got, err = Diff(a, b, 100)
	require.NoError(t, err)
	assert.Equal(t, []Hunk{{0, 1, 0, 0}, {20, 20, 19, 20}}, got)

	// Too different to align, but the same length, so compared byte by
	// byte.
	got, err = Diff([]byte("abcdefgh"), []byte("aBcdefgH"), 1)
	require.NoError(t, err)
	assert.Equal(t, []Hunk{{1, 2, 1, 2}, {7, 8, 7, 8}}, got)
}
