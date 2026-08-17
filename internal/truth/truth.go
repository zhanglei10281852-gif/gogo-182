// Package truth decides whether a touch is true.
//
// A touch is true when no row in it is rung twice. That is the whole rule, and it
// is what makes a peal a peal rather than a long noise: every row struck has to be
// one the band has not struck before. A composition that repeats a row is false
// and cannot be rung, however well it comes round.
//
// Finding the repeats means putting the rows in order, and the order they were
// rung in is the one thing about a touch that must survive being examined: it is
// the touch. So the rows are sorted in a list of this package's own and the
// caller's list is left exactly as it was handed over.
package truth

import (
	"fmt"
	"strings"

	"bellcast/internal/row"
)

// Repeat is one row that was rung more than once, and where.
type Repeat struct {
	Row   row.Row
	At    []int
	Times int
}

// String describes the repeat the way the report prints it.
func (r Repeat) String() string {
	places := make([]string, 0, len(r.At))
	for _, at := range r.At {
		places = append(places, fmt.Sprintf("%d", at))
	}
	return fmt.Sprintf("%s rung %d times, at rows %s", r.Row, r.Times, strings.Join(places, ", "))
}

// Result is what the check found.
type Result struct {
	Length   int
	Distinct int
	Repeats  []Repeat
	True     bool
}

// Render prints the verdict.
func (r Result) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "rows      %d struck, %d of them different\n", r.Length, r.Distinct)
	if r.True {
		fmt.Fprintf(&b, "verdict   the touch is true; no row is rung twice\n")
		return b.String()
	}
	fmt.Fprintf(&b, "repeats   %d rows are rung more than once\n", len(r.Repeats))
	shown := r.Repeats
	if len(shown) > 10 {
		shown = shown[:10]
	}
	for _, repeat := range shown {
		fmt.Fprintf(&b, "          %s\n", repeat)
	}
	if len(r.Repeats) > len(shown) {
		fmt.Fprintf(&b, "          ... and %d more\n", len(r.Repeats)-len(shown))
	}
	fmt.Fprintf(&b, "verdict   the touch is false and cannot be rung\n")
	return b.String()
}

// Check looks for rows rung twice.
//
// The rows are examined in a list of this package's own, because the list handed
// in is the touch itself: it is what will be printed, what the lines of the bells
// are read off, and what the music is counted in, and all of that depends on the
// rows still being in the order they were rung.
func Check(rows []row.Row) Result {
	result := Result{Length: len(rows)}
	if len(rows) == 0 {
		result.True = true
		return result
	}
	sorted := make([]row.Row, len(rows))
	copy(sorted, rows)
	row.SortRows(sorted)

	for at := 0; at < len(sorted); {
		run := 1
		for at+run < len(sorted) && sorted[at+run].Equal(sorted[at]) {
			run++
		}
		result.Distinct++
		if run > 1 {
			result.Repeats = append(result.Repeats, Repeat{
				Row:   sorted[at],
				Times: run,
				At:    positions(rows, sorted[at]),
			})
		}
		at += run
	}
	result.True = len(result.Repeats) == 0
	return result
}

// positions lists where a row was rung, counted from one.
func positions(rows []row.Row, want row.Row) []int {
	var out []int
	for at, held := range rows {
		if held.Equal(want) {
			out = append(out, at+1)
		}
	}
	return out
}
