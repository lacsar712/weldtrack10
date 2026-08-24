package track

import (
	"fmt"
	"strings"
)

// FanoutMark runs fn against every target — one weld-gun branch per target in
// the parallel multi-gun lineup — and returns a completion mark that is
// consistent with the worst branch, not the first one that happened to run.
//
// done is true only when every branch succeeded. A single branch failure
// (e.g. B枪 L3 open) must clear done, so a batch cannot report 全线焊完
// while a branch is still incomplete.
//
// Each branch error is collected, not just the first, so the mark reflects
// every failing branch instead of silently dropping later single-branch
// failures. The first error is wrapped (via %w) so errors.Is/As still reach
// the underlying branch cause; the failing branch names are listed in the
// message so no single-branch fault goes unrecorded.
func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	var failed []string
	var first error
	for _, t := range targets {
		if e := fn(t); e != nil {
			failed = append(failed, t)
			if first == nil {
				first = e
			}
		}
	}
	if len(failed) == 0 {
		return true, nil
	}
	mark := fmt.Sprintf("weldtrack fanout incomplete: %d/%d branches failed (%s)",
		len(failed), len(targets), strings.Join(failed, ", "))
	return false, fmt.Errorf("%s: %w", mark, first)
}
