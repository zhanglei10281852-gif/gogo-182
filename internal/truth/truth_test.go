package truth

import (
	"strings"
	"testing"

	"bellcast/internal/library"
	"bellcast/internal/row"
	"bellcast/internal/touch"
)

func rung(t *testing.T, name, calls string) []row.Row {
	t.Helper()
	m, err := library.Load(name)
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	var held *touch.Touch
	if calls == "" {
		held, err = touch.PlainCourse(m)
	} else {
		held, err = touch.Build(m, calls)
	}
	if err != nil {
		t.Fatalf("ring %s: %v", name, err)
	}
	return held.Rows()
}

func TestAPlainCourseIsTrue(t *testing.T) {
	for _, name := range []string{"plainbob4", "plainbob5", "plainbob6", "plainbob8",
		"grandsire5", "cambridge6", "original4"} {
		rows := rung(t, name, "")
		result := Check(rows)
		if !result.True {
			t.Errorf("the plain course of %s is false: %v", name, result.Repeats)
		}
		if result.Length != len(rows) || result.Distinct != len(rows) {
			t.Errorf("%s: %d rows, %d of them different", name, result.Length, result.Distinct)
		}
		if !strings.Contains(result.Render(), "the touch is true") {
			t.Errorf("%s: the verdict reads:\n%s", name, result.Render())
		}
	}
}

func TestACourseRungTwiceIsFalse(t *testing.T) {
	rows := rung(t, "plainbob4", "pppppp")
	result := Check(rows)
	if result.True {
		t.Fatalf("a course rung twice over is false")
	}
	if result.Length != 48 || result.Distinct != 24 {
		t.Fatalf("%d rows, %d of them different, want 48 and 24", result.Length, result.Distinct)
	}
	if len(result.Repeats) != 24 {
		t.Fatalf("%d rows are repeated, want 24", len(result.Repeats))
	}
	for _, repeat := range result.Repeats {
		if repeat.Times != 2 || len(repeat.At) != 2 {
			t.Fatalf("%s is rung %d times at %v", repeat.Row, repeat.Times, repeat.At)
		}
		if repeat.At[1]-repeat.At[0] != 24 {
			t.Fatalf("%s is rung at %v, want the two a course apart", repeat.Row, repeat.At)
		}
	}
	// The repeats come out in row order, so the report is the same every time.
	for at := 1; at < len(result.Repeats); at++ {
		if row.Compare(result.Repeats[at-1].Row, result.Repeats[at].Row) >= 0 {
			t.Fatalf("the repeats are not in row order at %d", at)
		}
	}
	rendered := result.Render()
	for _, want := range []string{
		"rows      48 struck, 24 of them different",
		"repeats   24 rows are rung more than once",
		"1234 rung 2 times, at rows 24, 48",
		"... and 14 more",
		"the touch is false and cannot be rung",
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, rendered)
		}
	}
}

// TestCheckLeavesTheRowsAsItFoundThem covers what the check must not disturb. The
// list of rows handed in is the touch: it is what gets printed, what the lines of
// the bells are read off, and what the music is counted in, and all of that
// depends on the rows still being in the order they were rung. Finding repeats
// means putting them in order, so the ordering has to be done on a list of the
// checker's own.
func TestCheckLeavesTheRowsAsItFoundThem(t *testing.T) {
	rows := rung(t, "plainbob6", "")
	before := make([]string, 0, len(rows))
	for _, held := range rows {
		before = append(before, held.String())
	}

	result := Check(rows)
	if !result.True {
		t.Fatalf("the plain course of Plain Bob Minor is true")
	}
	for at, held := range rows {
		if held.String() != before[at] {
			t.Fatalf("row %d was %s before the check and is %s after it", at+1, before[at], held)
		}
	}
	if !rows[len(rows)-1].IsRounds() {
		t.Fatalf("the course no longer ends on rounds; it ends on %s", rows[len(rows)-1])
	}
	if got, want := rows[0].String(), "214365"; got != want {
		t.Fatalf("the first row is now %s, want %s", got, want)
	}

	// A false touch is the case that matters most, because that is when the checker
	// has real work to do and real positions to report.
	rows = rung(t, "plainbob4", "pppppp")
	before = before[:0]
	for _, held := range rows {
		before = append(before, held.String())
	}
	result = Check(rows)
	if result.True {
		t.Fatalf("a course rung twice over is false")
	}
	for at, held := range rows {
		if held.String() != before[at] {
			t.Fatalf("row %d was %s before the check and is %s after it", at+1, before[at], held)
		}
	}
	if got, want := rows[0].String(), "2143"; got != want {
		t.Fatalf("the first row is now %s, want %s", got, want)
	}
	if !rows[23].IsRounds() || !rows[47].IsRounds() {
		t.Fatalf("the two rounds are no longer at rows 24 and 48")
	}
	// And the positions reported are positions in the touch as it was rung.
	for _, repeat := range result.Repeats {
		for _, at := range repeat.At {
			if at < 1 || at > len(rows) {
				t.Fatalf("%s is said to be at row %d of %d", repeat.Row, at, len(rows))
			}
			if !rows[at-1].Equal(repeat.Row) {
				t.Fatalf("%s is said to be at row %d, where %s was rung",
					repeat.Row, at, rows[at-1])
			}
		}
	}

	// Checking the same list twice gives the same answer, which it cannot if the
	// first check moved anything.
	first := Check(rows)
	second := Check(rows)
	if len(first.Repeats) != len(second.Repeats) || first.Distinct != second.Distinct {
		t.Fatalf("two checks of the same rows disagree: %d and %d repeats",
			len(first.Repeats), len(second.Repeats))
	}
	for at := range first.Repeats {
		if !first.Repeats[at].Row.Equal(second.Repeats[at].Row) {
			t.Fatalf("repeat %d differs between the two checks", at+1)
		}
		if len(first.Repeats[at].At) != len(second.Repeats[at].At) {
			t.Fatalf("repeat %d is at %v and then %v", at+1,
				first.Repeats[at].At, second.Repeats[at].At)
		}
		for i := range first.Repeats[at].At {
			if first.Repeats[at].At[i] != second.Repeats[at].At[i] {
				t.Fatalf("repeat %d is at %v and then %v", at+1,
					first.Repeats[at].At, second.Repeats[at].At)
			}
		}
	}
}

func TestNoRowsAtAll(t *testing.T) {
	result := Check(nil)
	if !result.True || result.Length != 0 || result.Distinct != 0 {
		t.Fatalf("%+v", result)
	}
}

func TestARepeatRungThreeTimes(t *testing.T) {
	rows := rung(t, "plainbob4", "bbb")
	result := Check(rows)
	if result.True {
		t.Fatalf("three bobs of Plain Bob Minimus ring the same lead three times over")
	}
	if result.Length != 24 || result.Distinct != 8 {
		t.Fatalf("%d rows, %d different, want 24 and 8", result.Length, result.Distinct)
	}
	for _, repeat := range result.Repeats {
		if repeat.Times != 3 || len(repeat.At) != 3 {
			t.Fatalf("%s is rung %d times at %v", repeat.Row, repeat.Times, repeat.At)
		}
	}
	if !strings.Contains(result.Render(), "rung 3 times") {
		t.Fatalf("the report does not say so:\n%s", result.Render())
	}
}
