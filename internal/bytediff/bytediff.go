// Package bytediff finds where two byte slices differ, using Myers's
// O(ND) difference algorithm, so that bytes inserted or removed part way
// through do not make everything after them look changed.
package bytediff

import "errors"

// ErrTooDifferent is returned by [Diff] when the slices differ by more
// edits than it was allowed to look for.
var ErrTooDifferent = errors.New("too many differences")

// minMatch is the fewest equal bytes that separate two hunks. Fewer than
// this between two changes is usually chance, so the changes are reported
// as one hunk.
const minMatch = 4

// A Hunk is a run of bytes that differs: a[AStart:AEnd] became
// b[BStart:BEnd]. One of the two may be empty, for bytes that were only
// removed or only inserted.
type Hunk struct {
	AStart, AEnd int
	BStart, BEnd int
}

// Diff returns the hunks that turn a into b, in order. Hunks are separated
// by at least four equal bytes.
//
// Diff finds the fewest single-byte insertions and deletions that turn a
// into b, and returns [ErrTooDifferent] if that takes more than maxEdits.
// The work and memory it needs grow with the square of the number of
// edits, so keep maxEdits to a few thousand. But when a and b are the same
// length, Diff compares them byte for byte unless removing and inserting
// bytes takes fewer edits than that (a changed byte counting as two), since
// a changed value is likelier than a removal and an insertion that happen
// to cancel out. So for slices of the same length it never fails.
func Diff(a, b []byte, maxEdits int) ([]Hunk, error) {
	prefix := commonPrefix(a, b)
	a, b = a[prefix:], b[prefix:]
	suffix := commonSuffix(a, b)
	a, b = a[:len(a)-suffix], b[:len(b)-suffix]

	var edits []Hunk
	if len(a) == len(b) {
		changes := changedBytes(a, b)
		var err error
		if edits, err = shortestEdits(a, b, min(maxEdits, 2*len(changes)-1)); err != nil {
			edits = changes
		}
	} else {
		var err error
		if edits, err = shortestEdits(a, b, maxEdits); err != nil {
			return nil, err
		}
	}
	hunks := merge(edits)
	for i := range hunks {
		hunks[i].AStart += prefix
		hunks[i].AEnd += prefix
		hunks[i].BStart += prefix
		hunks[i].BEnd += prefix
	}
	return hunks, nil
}

// shortestEdits returns a shortest list of single-byte edits that turns a
// into b, in order, each as a Hunk one byte long on one side.
func shortestEdits(a, b []byte, maxEdits int) ([]Hunk, error) {
	n, m := len(a), len(b)
	limit := min(n+m, maxEdits)
	// v[off+k] is the furthest x reached on diagonal k = x-y. trace[d]
	// holds v for diagonals -d to d after d edits, for walking back.
	off := limit + 1
	v := make([]int, 2*limit+3)
	var trace [][]int
	for d := 0; d <= limit; d++ {
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[off+k-1] < v[off+k+1]) {
				x = v[off+k+1] // insert b[y-1]
			} else {
				x = v[off+k-1] + 1 // delete a[x-1]
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[off+k] = x
			if x >= n && y >= m {
				trace = append(trace, append([]int(nil), v[off-d:off+d+1]...))
				return walkBack(trace, n, m), nil
			}
		}
		trace = append(trace, append([]int(nil), v[off-d:off+d+1]...))
	}
	return nil, ErrTooDifferent
}

// changedBytes returns a one-byte Hunk for each byte that differs between
// a and b, which are the same length, in order.
func changedBytes(a, b []byte) []Hunk {
	var changes []Hunk
	for i := range a {
		if a[i] != b[i] {
			changes = append(changes, Hunk{AStart: i, AEnd: i + 1, BStart: i, BEnd: i + 1})
		}
	}
	return changes
}

// walkBack follows trace back from (n, m) to (0, 0), and returns the edits
// on the way, in order.
func walkBack(trace [][]int, n, m int) []Hunk {
	edits := make([]Hunk, len(trace)-1)
	x, y := n, m
	for d := len(trace) - 1; d > 0; d-- {
		prev := func(k int) int { return trace[d-1][k+d-1] }
		k := x - y
		var pk int
		if k == -d || (k != d && prev(k-1) < prev(k+1)) {
			pk = k + 1
		} else {
			pk = k - 1
		}
		px := prev(pk)
		py := px - pk
		if pk == k+1 {
			edits[d-1] = Hunk{AStart: px, AEnd: px, BStart: py, BEnd: py + 1}
		} else {
			edits[d-1] = Hunk{AStart: px, AEnd: px + 1, BStart: py, BEnd: py}
		}
		x, y = px, py
	}
	return edits
}

// merge joins edits, in order, into hunks separated by at least minMatch
// equal bytes.
func merge(edits []Hunk) []Hunk {
	var hunks []Hunk
	for _, e := range edits {
		if len(hunks) > 0 {
			h := &hunks[len(hunks)-1]
			// The bytes between two edits are equal, and as many in a as in b.
			if e.AStart-h.AEnd < minMatch {
				h.AEnd, h.BEnd = e.AEnd, e.BEnd
				continue
			}
		}
		hunks = append(hunks, e)
	}
	return hunks
}

func commonPrefix(a, b []byte) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

func commonSuffix(a, b []byte) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[len(a)-1-i] != b[len(b)-1-i] {
			return i
		}
	}
	return n
}
