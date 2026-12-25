// Package command implements the uniq filter: it collapses each run of
// adjacent identical lines into a single line, matching GNU uniq semantics.
//
// Only ADJACENT duplicates are collapsed — non-adjacent repeats are preserved,
// exactly as the Unix tool behaves (uniq is typically preceded by sort).
package command

import (
	"bytes"
	"fmt"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// run is a run of adjacent equal lines: its first line and its length.
type run struct {
	first  []byte
	length int
}

// Uniq collapses each run of adjacent equal lines into its first line.
//
//   - U1: Without an option, the output is the first line of each run, in order.
//   - U2: UniqDuplicatesOnly (-d) selects the runs of 2 or more lines.
//     UniqUniqueOnly (-u) selects the runs of 1 line. Both together select
//     nothing.
//   - U3: UniqCount (-c) puts the length of the run before its line, in 7 columns
//     and a space.
//   - U4: UniqIgnoreCase (-i) compares lines without their case.
//   - U5: The line of a run follows as soon as the run ends. Memory does not
//     depend on the length of the input.
func Uniq(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{}, options...)
	return patterns.Scan(func() (func([]byte) ([][]byte, error), func() ([][]byte, error)) {
		var current run // the run of no lines, which render drops
		step := func(line []byte) ([][]byte, error) {
			if s.isEqual(current.first, line) {
				current.length++
				return nil, nil
			}
			ended := current
			current = run{first: line, length: 1}
			return s.render(ended), nil
		}
		return step, func() ([][]byte, error) { return s.render(current), nil }
	})
}

// isEqual compares two lines.
func (s Settings) isEqual(a, b []byte) bool {
	if s.ignoreCaseEnabled {
		return bytes.EqualFold(a, b)
	}
	return bytes.Equal(a, b)
}

// render returns the output line of a run, or nothing if s does not select it.
func (s Settings) render(r run) [][]byte {
	switch {
	case !s.selects(r):
		return nil
	case bool(s.countEnabled):
		return [][]byte{fmt.Appendf(nil, "%7d %s", r.length, r.first)}
	default:
		return [][]byte{r.first}
	}
}

// selects reports whether the run is a part of the output.
func (s Settings) selects(r run) bool {
	isDropped := bool(s.duplicatesOnlyEnabled) && r.length == 1 || bool(s.uniqueOnlyEnabled) && r.length > 1
	return r.length > 0 && !isDropped
}
